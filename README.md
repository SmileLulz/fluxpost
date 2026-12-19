# Fluxpost

A lightweight CLI for sending and editing Fluxer messages using TOML templates.

> [!IMPORTANT]
> I built this project for my personal use case. I am not accepting pull requests for now.
> Please fork it if you want to change something.

## Features

- Multiple Fluxer bot accounts with a selectable default bot.
- Secure bot token storage through the OS credential manager.
- TOML-based message templates.
- Nested template directories.
- Normal text messages, including multiline content.
- Rich embeds with authors, thumbnails, images, fields, and footers.
- Hexadecimal and numeric embed colors.
- Multiple embeds per message.
- File attachments and local image references in embeds.
- Send new messages and edit existing messages.
- Automatic message ID storage in the original template.
- Protection against accidental duplicate sends.
- Cross-platform Go builds.

## Requirements

### Building from source

- Go 1.27 or newer
- Git (for build metadata)
- Bash for the development scripts

### Runtime

Fluxpost requires an available native credential store for bot operations.

| Platform         | Credential storage                                |
| ---------------- | ------------------------------------------------- |
| Linux            | Secret Service through a provider such as KWallet |
| Windows          | Windows Credential Manager                        |
| macOS            | Keychain                                          |
| Android / Termux | Not currently supported for bot operations        |

Linux users need a working D-Bus session and an accessible Secret Service provider.

Termux is currently a build target only. Its binary can be cross-compiled, but the current credential-storage library does not provide an Android backend.

## Building

Clone the repository:

```bash
git clone https://github.com/SmileLulz/fluxpost.git
cd fluxpost
```

Build for your current platform:

```bash
./build.sh go
```

Run Fluxpost:

```bash
./fluxpost --help
```

Run the tests:

```bash
./test.sh
```

### Windows

```bat
build.bat go
fluxpost.exe --help
test.bat
```

## Quick start

### 1. Add a bot

```bash
fluxpost bot
```

Select `N` to add a bot.

Fluxpost will ask for:

1. Your Fluxer bot token.
2. A custom name for the bot.

The token is validated through the Fluxer API. The original application name is retrieved automatically and used as the suggested custom name.

The first registered bot automatically becomes the default.

Bot management options:

| Option | Action                 |
| ------ | ---------------------- |
| `N`    | Add a new bot          |
| `B`    | Select the default bot |
| `D`    | Delete a bot           |
| `Q`    | Back / quit            |

### 2. Generate templates

```bash
fluxpost gen
```

This generates:

```text
templates/
├── small.toml
└── complete.toml
```

The files are placed in the configured templates directory.

Existing files are never overwritten.

### 3. Edit a template

Open `small.toml` and configure its channel ID and message content.

```toml
channel_id = "YOUR_CHANNEL_ID"
message_id = ""

content = "Hello from Fluxpost!"
```

### 4. Send a message

```bash
fluxpost send small
```

Fluxpost sends the message using the default bot and automatically writes the returned message ID into the template.

## Sending messages

### Normal messages

```toml
channel_id = "YOUR_CHANNEL_ID"
message_id = ""

content = """
Hello everyone!

The server is now online.
Enjoy your stay!
"""
```

Multiline content uses TOML's triple-quoted strings.

### Rich embeds

```toml
channel_id = "YOUR_CHANNEL_ID"
message_id = ""

content = "A new announcement is available!"

[[embeds]]
title = "Server Announcement"
description = "Our latest update is now available."
url = "https://example.com/"
color = "#579326"

[embeds.author]
name = "Server Administration"
url = "https://example.com/"

[embeds.footer]
text = "Official announcements"

[[embeds.fields]]
name = "Version"
value = "2.0.0"
inline = true

[[embeds.fields]]
name = "Status"
value = "Available"
inline = true
```

### Embed colors

Hexadecimal colors are supported:

```toml
color = "#579326"
color = "#593"
```

Numeric colors are also supported:

```toml
color = 5739302
color = 0x579326
```

Hexadecimal color strings must be quoted.

### Multiple embeds

Repeat `[[embeds]]` to add additional embeds to the same message.

Fluxer supports up to 10 embeds per message.

## File attachments

Attachments are declared using `[[attachments]]`.

Relative file paths are resolved against the directory containing the TOML template.

```toml
channel_id = "YOUR_CHANNEL_ID"
message_id = ""

content = "Check out our new server banner!"

[[attachments]]
file = "images/banner.png"
filename = "banner.png"
title = "Server Banner"
description = "Official server banner"
spoiler = false

[[embeds]]
title = "New Server Banner"
description = "Our updated server artwork."

[embeds.image]
url = "attachment://banner.png"
description = "Server banner"
```

Supported attachment properties:

| Property      | Description                      |
| ------------- | -------------------------------- |
| `file`        | Local file path                  |
| `filename`    | Optional uploaded filename       |
| `title`       | Optional attachment title        |
| `description` | Optional description             |
| `spoiler`     | Mark the attachment as a spoiler |

Absolute paths and home-relative paths are also supported.

The current local upload limit is 25 MiB per file, with a maximum of 10 attachments per message.

Both images and other file types can be uploaded.

## Sending from nested directories

Templates can be organized into nested directories.

Example:

```text
templates/
├── small.toml
├── announcements/
│   └── server-online.toml
└── games/
    └── minecraft/
        └── update.toml
```

Send messages using their directory segments:

```bash
fluxpost send small

fluxpost send announcements server-online

fluxpost send games minecraft update
```

The `.toml` extension is optional.

Filename case is preserved.

## Selecting a bot

By default, Fluxpost uses the configured default bot.

Select another bot with `--bot`:

```bash
fluxpost send --bot "Announcements" announcement

fluxpost send announcement --bot "Announcements"

fluxpost edit --bot "Game Updates" games minecraft update
```

Bot names are matched without regard to letter case.

## Editing existing messages

After a successful send, Fluxpost automatically stores the returned message ID in the template.

Use `edit` to modify that existing message:

```bash
fluxpost edit announcement
```

You can also select a different bot:

```bash
fluxpost edit --bot "Announcements" announcement
```

Only explicitly supplied editable properties are updated.

For example, to change only the message content:

```toml
channel_id = "YOUR_CHANNEL_ID"
message_id = "EXISTING_MESSAGE_ID"

content = "Updated announcement!"
```

To clear the existing content:

```toml
content = ""
```

To remove all embeds:

```toml
embeds = []
```

To remove all attachments:

```toml
attachments = []
```

Omitting a property preserves the corresponding existing message property.

Supplying a new attachment list replaces the existing attachment list. Include existing attachments again when they should be retained.

The `message_id` is preserved when editing.

## Duplicate-send protection

When a template already contains a `message_id`, `send` asks for confirmation before creating another message.

```bash
fluxpost send announcement
```

Use `--force` to skip confirmation:

```bash
fluxpost send --force announcement
```

The previous Fluxer message is never deleted or modified by `send`.

Use `edit` when you intend to modify an existing message.

## Configuration and storage

Fluxpost creates its configuration and data directories automatically.

### Linux

```text
~/.config/fluxpost/
└── config.toml

~/.local/share/fluxpost/
├── bots.toml
└── templates/
```

`XDG_CONFIG_HOME` and `XDG_DATA_HOME` are respected.

### Windows

```text
%APPDATA%\fluxpost\
└── config.toml

%LOCALAPPDATA%\fluxpost\
├── bots.toml
└── templates\
```

### macOS

```text
~/Library/Application Support/fluxpost/
├── config.toml
├── bots.toml
└── templates/
```

### Configuration file

The configuration file is written in TOML.

```toml
templates_directory = "/path/to/my/templates"
```

The default template directory on Linux is:

```text
~/.local/share/fluxpost/templates
```

Relative template directory paths are resolved relative to the configuration file's directory.

### Bot credentials

Bot metadata is stored in `bots.toml`.

Actual bot tokens are stored separately in the OS credential manager. They are not written into Fluxpost TOML files.

## Commands

| Command             | Description                        |
| ------------------- | ---------------------------------- |
| `fluxpost bot`      | Manage bot accounts                |
| `fluxpost gen`      | Generate default message templates |
| `fluxpost generate` | Alias for `gen`                    |
| `fluxpost send`     | Send a message from a template     |
| `fluxpost edit`     | Edit an existing message           |

### Global options

| Option            | Description              |
| ----------------- | ------------------------ |
| `-h`, `--help`    | Show help                |
| `-v`, `--version` | Show version information |

### Message command options

| Option         | Description                                    |
| -------------- | ---------------------------------------------- |
| `--bot <name>` | Select a specific bot                          |
| `--force`      | Skip duplicate-send confirmation (`send` only) |
| `-h`, `--help` | Show command help                              |

Options must appear before the complete positional template path or after all of its path segments.

Options cannot be inserted between template path segments.

## Development

Useful development commands:

| Command              | Description                           |
| -------------------- | ------------------------------------- |
| `./build.sh go`      | Build for the current platform        |
| `./build.sh test`    | Run formatting checks, vet, and tests |
| `./build.sh cross`   | Cross-compile all configured targets  |
| `./build.sh linux`   | Build Linux targets                   |
| `./build.sh darwin`  | Build macOS targets                   |
| `./build.sh windows` | Build Windows targets                 |
| `./build.sh termux`  | Build Android/arm64 binary            |
| `./build.sh arch`    | Build an Arch Linux package           |
| `./build.sh deb`     | Build a Debian package                |
| `./build.sh rpm`     | Build an RPM package                  |
| `./clean.sh`         | Remove generated build artifacts      |

The cross-compilation matrix includes:

| Platform         | Architectures                |
| ---------------- | ---------------------------- |
| Linux            | amd64, arm64, armv7, riscv64 |
| macOS            | amd64, arm64                 |
| Windows          | amd64, arm64                 |
| Android / Termux | arm64 (build-only)           |

Android/Termux does not currently have a supported native credential-storage backend.

## Packaging

Packaging configuration is located in `packaging/`.

Arch Linux:

```bash
./build.sh arch
```

Debian / Ubuntu:

```bash
./build.sh deb
```

Fedora / RHEL:

```bash
./build.sh rpm
```

Prebuilt binaries and packages are published through GitHub Releases.

## License

[GNU General Public License v3.0 only](LICENSE)
