# Beaconcast

Beaconcast renders scripted console demos as animated SVGs and looping GIFs.
Write the commands and responses in TOML. Rendering happens offline and
never executes the commands.

## Console themes

Both themes render the [same scene](examples/situational-awareness.toml)
and follow your GitHub color scheme. The scene recreates the output of TrustedSec's
[Situational Awareness BOFs](https://github.com/trustedsec/CS-Situational-Awareness-BOF)
on a fictional host.

### Cobalt Strike (default)

<picture>
  <source media="(prefers-color-scheme: light)" srcset="examples/situational-awareness-light.svg">
  <img alt="Cobalt Strike theme with an Event Log tab and a beacon prompt" src="examples/situational-awareness-dark.svg">
</picture>

[Dark](examples/situational-awareness-dark.svg) · [Light](examples/situational-awareness-light.svg)

### Havoc Professional

<picture>
  <source media="(prefers-color-scheme: light)" srcset="examples/situational-awareness-havoc-pro-light.svg">
  <img alt="Havoc Professional theme with a centered session table and timestamped output" src="examples/situational-awareness-havoc-pro-dark.svg">
</picture>

[Dark](examples/situational-awareness-havoc-pro-dark.svg) · [Light](examples/situational-awareness-havoc-pro-light.svg)

## Install

```bash
go install github.com/rubyattack3r/beaconcast/cmd/beaconcast@latest
```

To try the CLI with Nix, run `nix run github:rubyattack3r/beaconcast -- --help`.
For Docker, build the image and check the CLI help.

```bash
docker build -t beaconcast https://github.com/rubyattack3r/beaconcast.git
docker run --rm beaconcast --help
```

## Quick start

Save this scene as `demo.toml`.

```toml
[session]
user = "alice"
computer = "WKS01"

[[command]]
input = "whoami"

  [[command.event]]
  at = 0.15
  kind = "task"
  text = "Tasked beacon to run whoami BOF (T1033)"

  [[command.event]]
  at = 0.9
  kind = "checkin"
  bytes = 2048

  [[command.event]]
  at = 1.6
  kind = "output"
  text = 'contoso\alice'
```

Render the scene with the default Cobalt Strike theme. To compare it with
Havoc Professional in light mode, give the second render its own filenames.

```bash
beaconcast render demo.toml
beaconcast render --theme havoc-pro --mode light --svg havoc.svg --gif havoc.gif demo.toml
```

## Embed in a README

The first command above writes `demo.svg` and `demo.gif`. Generate a light
SVG of the same scene so GitHub can switch with the reader’s color scheme.

```bash
beaconcast render --mode light --svg demo-light.svg --gif - demo.toml
```

Add this HTML to your README.

```html
<picture>
  <source media="(prefers-color-scheme: light)" srcset="demo-light.svg">
  <img alt="Animated console showing the sample command and its output" src="demo.svg">
</picture>
```

Use the GIF in apps that lack animated SVG support.

## Commands

| Command | Purpose |
|---|---|
| `beaconcast render SCENE.toml` | Write animated SVG and GIF files beside the scene. Set `--svg` or `--gif` to a path or `-` to skip that output. |
| `beaconcast frame SCENE.toml` | Write one still frame as PNG or SVG, with `--at SECONDS` and `-o PATH` |
| `beaconcast scene validate SCENE.toml` | Check a scene without rendering it and print its length and size |

All three commands accept [`--theme`](docs/console.md#themes) and
[`--mode`](docs/console.md#color-modes). See the [scene format](docs/scene-format.md)
for timing, session fields, and limits, and the [event reference](docs/console.md#events)
for how each event appears in the console.

Choose separate files for the scene and each output. The CLI checks file
identity before writing, including links and names your filesystem treats as equivalent.

`frame` defaults to the last instant before the loop repeats (`--at -1`). Otherwise,
use a finite time in seconds from zero up to, but excluding, the loop duration.

## Go library

Use `beaconcast.Load` to load and lay out a scene. An empty
`beaconcast.Overrides{}` keeps the settings from the file.

```go
package main

import (
	"bytes"
	"log"
	"os"

	"github.com/rubyattack3r/beaconcast"
	"github.com/rubyattack3r/beaconcast/render"
)

func main() {
	doc, err := beaconcast.Load("demo.toml", beaconcast.Overrides{})
	if err != nil {
		log.Fatal(err)
	}

	svg, err := render.SVG(doc)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("demo.svg", svg, 0o644); err != nil {
		log.Fatal(err)
	}

	var gif bytes.Buffer
	if err := render.GIF(&gif, doc, 12, doc.Background); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("demo.gif", gif.Bytes(), 0o644); err != nil {
		log.Fatal(err)
	}
}
```

## Development

```bash
nix develop     # Go, linters, and release tools at pinned versions
make check      # format, vet, lint, license check, tests, and build
make examples   # re-render examples/
nix flake check # reproduce the packaged build
```

[The architecture](docs/architecture.md) explains how scenes become frames.

## License

Beaconcast is released under the [MIT License](LICENSE). See
[the third-party notices](THIRD_PARTY_NOTICES.md) for the embedded font,
dependencies, and trademarks.
