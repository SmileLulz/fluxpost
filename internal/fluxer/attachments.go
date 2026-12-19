package fluxer

// DirectAttachment describes an attachment uploaded in the same
// multipart message request.
type DirectAttachment struct {
	ID          int    `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type,omitempty"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	Flags       int    `json:"flags,omitempty"`
}

// FilePart represents the actual local file to upload.
// Index must match the corresponding DirectAttachment.ID.
type FilePart struct {
	Index       int
	Path        string
	Filename    string
	ContentType string
}
