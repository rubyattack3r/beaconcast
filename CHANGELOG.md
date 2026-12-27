# Changelog

All notable changes to this project are documented in this file. The format
is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

## [0.2.1] - 2026-12-27

### Changed

- Animated SVGs support up to 1,200 blink transitions per document. This
  covers every valid scene and bounds work for custom Go documents.

### Fixed

- Protect scene files and other outputs from accidental overwrites when
  output paths coincide.
- Count gaps only between commands and reject nonfinite scene values and
  zero-duration loops. Accept exact loop and GIF frame limits despite rounding.
- Capture the final instant of short loops and reject out-of-range frame times.
- Preserve short SVG durations and synchronize cursor blinking with raster frames.
- Support pointer shapes in Go documents and isolate font faces across
  concurrent renders.

## [0.2.0] - 2026-12-27

### Added

- Added the `havoc-pro` console theme in dark and light modes. Select it
  with `--theme havoc-pro` or `theme = "havoc-pro"` in a scene.

### Fixed

- Long window titles, session tabs, and status text now widen the image
  to avoid clipping and overlap with the check-in counter.

### Security

- Updated Go to 1.26.12 and Brotli to 1.2.8 to pick up security fixes.

## [0.1.0] - 2026-10-10

### Added

- `beaconcast render` writes an animated SVG and a looping GIF of a scene.
- `beaconcast frame` writes a single still frame as PNG or SVG.
- `beaconcast scene validate` checks a scene without rendering it.
- TOML scene format for typed commands and their `task`, `checkin`,
  `output`, `info`, and `error` events, with adjustable timing and speed.
- Client layout with a session table, Beacon tab, console, status bar, and
  `beacon>` input line.
- Dark and light color modes.
- Console scrolling within a maximum window height.
- Configurable session table columns, including custom columns.
- Go packages for loading scenes, laying out the console, and rendering.
- Example scene using TrustedSec's Situational Awareness BOF output.
