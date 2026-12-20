# Changelog

## [1.0.0] - 2026-12-20

### Added

- Added the other Arch Linux architecture builds in the release workflow.

### Changed

- CI runs only when pushed with `v` tag.

### Removed

- Completely removed Termux/Android support. Because I don't want to build an entire keyring interface for Android.

## [0.9.9] - 2026-12-20

### Fixed

- Build issues
- Some other small warnings

### Removed

- Unused `selectBot()` method from `internal/messaging/sender.go`

## [0.9.8] - 2026-12-20

### Added

- Interactive multi-bot management.
- Default bot selection and local bot deletion.
- Native OS credential storage for Linux, Windows, and macOS.
- Fluxer API authentication and application identity retrieval.
- TOML configuration and message templates.
- Small and complete template generation.
- Nested template directory support.
- Plain text and multiline message publishing.
- Rich embeds with author, thumbnail, image, footer, and fields.
- Hexadecimal and numeric embed colors.
- Multiple embeds per message.
- Allowed mention configuration.
- Local file attachments with multipart uploads.
- Attachment references in embed images and thumbnails.
- Existing message editing.
- Automatic message ID persistence.
- Duplicate-send confirmation and `--force`.
- Comment-preserving TOML message ID updates.
- Cross-platform build and packaging support.

### Security

- Bot tokens are stored separately in native credential managers.
- No automatic plaintext credential fallback.
- Template path traversal protection.
- Atomic configuration, registry, and template updates.
- Masked bot token input.

### Packaging and documentation

- Updated project documentation and manual page.
- Arch Linux, Debian, and RPM package metadata.
- Automated tests, cross-compilation, and release workflows.
