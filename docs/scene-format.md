# Scene format

A scene is a TOML file. Unknown keys are errors. See [limits](#limits)
for the maximum file size, duration, and image dimensions.

## Top level

| Key | Default | Meaning |
|---|---|---|
| `theme` | `beacon` | [Console theme](console.md#themes), `beacon` or `havoc-pro`. Override with `--theme` |
| `mode` | `dark` | Color mode, `dark` or `light`; `--mode` overrides it |
| `title` | none | Text in the window's title bar |
| `height` | `640` | Maximum window height in pixels (300–4096); the console scrolls when output exceeds it |

## `[timing]`

Times are in seconds and must be finite and non-negative. An explicit
`0` is honored as long as the whole loop has a positive duration.
The gap between commands applies only when another command follows. `speed` is a multiplier.

| Key | Default | Meaning |
|---|---|---|
| `start` | `1.0` | Before the first keystroke |
| `type_interval` | `0.05` | Between keystrokes |
| `after_typing` | `0.45` | Extra pause before Enter, after the last typing interval |
| `between` | `1.4` | After a command's last event, before the next command |
| `hold` | `4.0` | After the final event, before the loop restarts |
| `speed` | `1.0` | Playback multiplier from 0.1 to 10 for all timings and event times |

## `[session]`

| Key | Default | Meaning |
|---|---|---|
| `external` | same as `internal` | External address column |
| `internal` | `10.10.10.20` | Internal address column and Beacon tab |
| `listener` | `https` | Listener column |
| `user` | `user` | User column and status bar |
| `computer` | `HOST` | Computer column and status bar |
| `process` | `rundll32.exe` | Process column |
| `pid` | `4120` | PID column, Beacon tab, and status bar |
| `arch` | `x64` | Arch column and status bar |
| `note` | empty | Note column |
| `columns` | [theme defaults](console.md#session-table) | Session table columns in order |
| `extra` | none | Custom column values and optional `havoc-pro` session details |

## `[[command]]`

Set `input` to the single line the operator types. List any
`[[command.event]]` entries in time order.

| Key | Meaning |
|---|---|
| `at` | Seconds after the command is entered |
| `kind` | `task`, `checkin`, `output`, `info`, or `error` |
| `text` | Message text; may contain newlines. Required except for `checkin` |
| `bytes` | Payload size reported by a `checkin` (optional) |

See [the console](console.md#events) for the lines each kind prints.

TOML literal strings (`'...'`) keep Windows backslashes as written; in basic
strings (`"..."`) write `\\` for a backslash.

## Limits

| Limit | Value |
|---|---|
| Scene file size | 1 MiB |
| Commands | 100 |
| Events per command | 200 |
| Input length | 400 characters |
| Event text lines in the scene | 1,000 |
| Loop length | Greater than zero and at most 600 seconds after speed scaling |
| Session table columns | 20, with names up to 24 and extra values up to 64 characters |
| Laid-out image size | 4096 × 4096 pixels |
| GIF frames | 6,000, at 1–50 frames per second |
| SVG blink transitions | 1,200 across distinct animation windows per document |
