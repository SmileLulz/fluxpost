package fluxer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func (c *Client) messageRequest(
	ctx context.Context,
	method string,
	token string,
	channelID string,
	messageID string,
	payload any,
	files []FilePart,
) (Message, error) {
	token = strings.TrimSpace(token)

	if token == "" {
		return Message{}, fmt.Errorf("bot token cannot be empty")
	}

	if !validSnowflake(channelID) {
		return Message{}, fmt.Errorf("invalid channel ID")
	}

	if method == http.MethodPatch && !validSnowflake(messageID) {
		return Message{}, fmt.Errorf("invalid message ID")
	}

	if len(files) > 10 {
		return Message{}, fmt.Errorf("at most 10 files can be uploaded")
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return Message{}, fmt.Errorf("encode message request: %w", err)
	}

	base, err := c.discoverAPIBase(ctx)
	if err != nil {
		return Message{}, err
	}

	endpoint := base + "/channels/" + url.PathEscape(channelID) + "/messages"

	if method == http.MethodPatch {
		endpoint += "/" + url.PathEscape(messageID)
	}

	var requestBody io.Reader = bytes.NewReader(body)
	contentType := "application/json"

	var pipeReader *io.PipeReader
	var writerDone <-chan error

	if len(files) > 0 {
		var err error

		pipeReader, contentType, writerDone, err = multipartBody(body, files)
		if err != nil {
			return Message{}, err
		}

		requestBody = pipeReader
	}

	req, err := http.NewRequestWithContext(
		ctx,
		method,
		endpoint,
		requestBody,
	)
	if err != nil {
		if pipeReader != nil {
			pipeReader.Close()
			<-writerDone
		}

		return Message{}, fmt.Errorf("create message request: %w", err)
	}

	req.Header.Set("Authorization", "Bot "+token)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Fluxpost")

	resp, requestErr := c.httpClient().Do(req)

	if requestErr != nil {
		if pipeReader != nil {
			_ = pipeReader.CloseWithError(requestErr)

			if writerErr := <-writerDone; writerErr != nil {
				return Message{}, fmt.Errorf(
					"write multipart request: %w",
					writerErr,
				)
			}
		}

		return Message{}, fmt.Errorf(
			"Fluxer message request failed: %w",
			requestErr,
		)
	}

	if pipeReader != nil {
		writerErr := <-writerDone
		_ = pipeReader.Close()

		if writerErr != nil {
			resp.Body.Close()

			return Message{}, fmt.Errorf(
				"write multipart request: %w",
				writerErr,
			)
		}
	}

	defer resp.Body.Close()

	responseBody, err := io.ReadAll(
		io.LimitReader(resp.Body, maxAPIResponseSize+1),
	)
	if err != nil {
		return Message{}, fmt.Errorf("read Fluxer response: %w", err)
	}

	if len(responseBody) > maxAPIResponseSize {
		return Message{}, fmt.Errorf("Fluxer response exceeded the size limit")
	}

	if resp.StatusCode != http.StatusOK {
		return Message{}, &APIError{
			StatusCode: resp.StatusCode,
			Body:       sanitizeAPIError(responseBody),
		}
	}

	var message Message

	if err := json.Unmarshal(responseBody, &message); err != nil {
		return Message{}, fmt.Errorf("decode Fluxer message: %w", err)
	}

	if !validSnowflake(message.ID) {
		return Message{}, fmt.Errorf("Fluxer returned an invalid message ID")
	}

	if method == http.MethodPatch && message.ID != messageID {
		return Message{}, fmt.Errorf("Fluxer returned an unexpected message ID")
	}

	if message.ChannelID != "" && message.ChannelID != channelID {
		return Message{}, fmt.Errorf("Fluxer returned an unexpected channel ID")
	}

	return message, nil
}

func multipartBody(
	payload []byte,
	files []FilePart,
) (*io.PipeReader, string, <-chan error, error) {
	reader, writer := io.Pipe()
	form := multipart.NewWriter(writer)

	done := make(chan error, 1)

	go func() {
		err := writeMultipart(form, payload, files)

		if err != nil {
			_ = writer.CloseWithError(err)
		} else {
			_ = writer.Close()
		}

		done <- err
	}()

	return reader, form.FormDataContentType(), done, nil
}

func writeMultipart(
	form *multipart.Writer,
	payload []byte,
	files []FilePart,
) error {
	payloadPart, err := form.CreateFormField("payload_json")
	if err != nil {
		return err
	}

	if _, err := payloadPart.Write(payload); err != nil {
		return err
	}

	for _, file := range files {
		if file.Index < 0 || file.Index >= 10 {
			return fmt.Errorf("invalid attachment index %d", file.Index)
		}

		if file.Filename == "" ||
			strings.ContainsAny(file.Filename, `/\`) {
			return fmt.Errorf("invalid upload filename %q", file.Filename)
		}

		source, err := os.Open(file.Path)
		if err != nil {
			return fmt.Errorf(
				"open attachment %q: %w",
				file.Path,
				err,
			)
		}

		info, statErr := source.Stat()
		if statErr != nil {
			source.Close()
			return statErr
		}

		if !info.Mode().IsRegular() {
			source.Close()
			return fmt.Errorf(
				"attachment %q is not a regular file",
				file.Path,
			)
		}

		contentType := file.ContentType
		if contentType == "" {
			contentType = mime.TypeByExtension(
				filepath.Ext(file.Filename),
			)
		}
		if contentType == "" {
			contentType = "application/octet-stream"
		}

		header := make(textproto.MIMEHeader)

		header.Set(
			"Content-Disposition",
			mime.FormatMediaType(
				"form-data",
				map[string]string{
					"name":     "files[" + strconv.Itoa(file.Index) + "]",
					"filename": file.Filename,
				},
			),
		)

		header.Set("Content-Type", contentType)

		part, err := form.CreatePart(header)
		if err != nil {
			source.Close()
			return err
		}

		_, copyErr := io.Copy(part, source)
		closeErr := source.Close()

		if copyErr != nil {
			return fmt.Errorf(
				"upload attachment %q: %w",
				file.Filename,
				copyErr,
			)
		}

		if closeErr != nil {
			return closeErr
		}
	}

	return form.Close()
}
