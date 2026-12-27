# Console

## Themes

The Cobalt Strike theme (`beacon`, the default) shows the Event Log and
Beacon tabs, a `beacon>` prompt, and the time since the last check-in.

To use the Havoc Professional theme, set `theme = "havoc-pro"` at the top
of a scene or override the theme for one run.

```sh
beaconcast frame --theme havoc-pro -o preview.png examples/situational-awareness.toml
```

This theme shows a single session tab, timestamps relative to the
start of the scene, and a `>>>` prompt. The status bar shows the host,
process, PID, architecture, and user. The toolbar represents one target
and one session with no pivots or elevated sessions.

The window widens to fit the title, tabs, table, transcript, and status
bar, up to the [layout limit](scene-format.md#limits). The Beacon theme’s idle cursor
starts visible each time it appears and blinks every half second.

## Events

| Event | Console output |
|---|---|
| `task` | `[*]` line with the text |
| `checkin` | `[+] host called home, sent: N bytes` (bytes optional) |
| `output` | `[+] received output:` followed by the text |
| `info` | `[*]` line with the text |
| `error` | `[-]` line with the text |

`checkin` and `output` also reset the session's `last` column and the Beacon
status bar's `last:` counter.

## Session table

| Theme | Default columns in display order |
|---|---|
| `beacon` | `external`, `internal`, `listener`, `user`, `computer`, `note`, `process`, `pid`, `arch`, `last` |
| `havoc-pro` | `listener`, `user`, `computer` (Host), `domain`, `process`, `pid`, `arch`, `system`, `last` |

In `havoc-pro`, set `domain` and `system` in `session.extra` to fill those
cells. The tab uses `session_id` and `domain` when available, falling back
to the PID and computer name.

```toml
[session]
extra = { domain = "contoso.lab", system = "Windows 10", session_id = "DEMO-01" }
```

An explicit `session.columns` list overrides either theme's defaults. Give
each custom column a matching value in `session.extra`.

```toml
[session]
columns = ["internal", "user", "computer", "sleep", "last"]
extra = { sleep = "60s 10%" }
```

Columns widen to fit their heading and value. The window also reserves space
for the title, session tab, and status bar, even when their fields are hidden
in the table. The [image size limit](scene-format.md#limits) still applies.

## Color modes

Use [`mode`](scene-format.md#top-level) or `--mode` to select `dark`
(default) or `light`. The transcript stays dark in both modes.

For PNG and GIF, `--background` sets the color behind the rounded corners.
It defaults to white in light mode. In dark mode it defaults to `#0d1117`
for `beacon` and `#414454` for `havoc-pro`.
