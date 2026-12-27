package render

import (
	"bytes"
	"encoding/xml"
	"flag"
	"image"
	"image/draw"
	"image/gif"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rubyattack3r/beaconcast/console"
	bdraw "github.com/rubyattack3r/beaconcast/draw"
	"github.com/rubyattack3r/beaconcast/scene"
)

var update = flag.Bool("update", false, "rewrite golden frames in testdata")

var styles = []struct{ name, theme, mode string }{
	{"dark", scene.ThemeBeacon, scene.ModeDark},
	{"light", scene.ThemeBeacon, scene.ModeLight},
	{"havoc-pro-dark", scene.ThemeHavocPro, scene.ModeDark},
	{"havoc-pro-light", scene.ThemeHavocPro, scene.ModeLight},
}

func example(t *testing.T, theme, mode string) *bdraw.Document {
	t.Helper()
	sc, err := scene.Load("../examples/situational-awareness.toml")
	if err != nil {
		t.Fatal(err)
	}
	sc.Theme, sc.Mode = theme, mode
	doc, err := console.Build(sc)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestSVGIsDeterministicXML(t *testing.T) {
	for _, style := range styles {
		name := style.name
		doc := example(t, style.theme, style.mode)
		first, err := SVG(doc)
		if err != nil {
			t.Fatal(err)
		}
		second, _ := SVG(doc)
		if !bytes.Equal(first, second) {
			t.Errorf("%s: SVG output differs between runs", name)
		}
		decoder := xml.NewDecoder(bytes.NewReader(first))
		for {
			if _, err := decoder.Token(); err == io.EOF {
				break
			} else if err != nil {
				t.Fatalf("%s: invalid XML: %v", name, err)
			}
		}
		if !strings.Contains(string(first), "@font-face") || !strings.Contains(string(first), "@keyframes k0{") || !strings.Contains(string(first), `<g class="k0">`) {
			t.Errorf("%s: SVG lacks embedded font or animation", name)
		}
	}
}

// TestGIFMatchesFrames replays the GIF and compares every frame with a
// directly rendered frame at the same time.
func TestGIFMatchesFrames(t *testing.T) {
	for _, style := range styles {
		name := style.name
		doc := example(t, style.theme, style.mode)
		var buffer bytes.Buffer
		if err := GIF(&buffer, doc, 12, doc.Background); err != nil {
			t.Fatal(err)
		}
		var repeat bytes.Buffer
		if err := GIF(&repeat, doc, 12, doc.Background); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(buffer.Bytes(), repeat.Bytes()) {
			t.Errorf("%s: GIF output differs between runs", name)
		}
		decoded, err := gif.DecodeAll(&buffer)
		if err != nil {
			t.Fatal(err)
		}
		if decoded.LoopCount != 0 {
			t.Errorf("%s: GIF does not loop forever", name)
		}
		canvas := image.NewRGBA(image.Rect(0, 0, decoded.Config.Width, decoded.Config.Height))
		elapsed := 0
		for i, frame := range decoded.Image {
			draw.Draw(canvas, frame.Bounds(), frame, frame.Bounds().Min, draw.Over)
			want, err := Frame(doc, float64(elapsed)/100+0.001, doc.Background)
			if err != nil {
				t.Fatal(err)
			}
			if bad := mismatch(canvas, want); bad > 0.002 {
				t.Fatalf("%s: frame %d at %dcs differs in %.2f%% of pixels", name, i, elapsed, bad*100)
			}
			elapsed += decoded.Delay[i]
		}
		if want := int(math.Round(doc.Duration * 100)); elapsed < want-2 || elapsed > want+2 {
			t.Errorf("%s: GIF lasts %dcs, want %dcs", name, elapsed, want)
		}
	}
}

// mismatch returns the fraction of pixels that differ noticeably. Palette
// quantization may shift rare antialiasing shades slightly.
func mismatch(a, b *image.RGBA) float64 {
	bad := 0
	for i := 0; i < len(a.Pix); i += 4 {
		for c := 0; c < 3; c++ {
			if d := int(a.Pix[i+c]) - int(b.Pix[i+c]); d > 24 || d < -24 {
				bad++
				break
			}
		}
	}
	return float64(bad) / float64(len(a.Pix)/4)
}

// TestGoldenFrames compares rendered frames with reviewed snapshots.
// Regenerate them with: go test ./render -update
func TestGoldenFrames(t *testing.T) {
	for _, style := range styles {
		name := style.name
		doc := example(t, style.theme, style.mode)
		moments := []struct {
			label string
			at    float64
		}{{"typing", 1.12}, {"middle", doc.Duration / 2}, {"end", doc.Duration - 0.05}}
		for _, moment := range moments {
			got, err := Frame(doc, moment.at, doc.Background)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join("testdata", name+"-"+moment.label+".png")
			if *update {
				var buffer bytes.Buffer
				if err := png.Encode(&buffer, got); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, buffer.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
				continue
			}
			file, err := os.Open(path)
			if err != nil {
				t.Fatalf("%v (run go test ./render -update)", err)
			}
			want, err := png.Decode(file)
			if closeErr := file.Close(); closeErr != nil {
				t.Fatal(closeErr)
			}
			if err != nil {
				t.Fatal(err)
			}
			wantRGBA := image.NewRGBA(want.Bounds())
			draw.Draw(wantRGBA, want.Bounds(), want, image.Point{}, draw.Src)
			if got.Bounds() != wantRGBA.Bounds() {
				t.Fatalf("%s: size %v, golden %v", path, got.Bounds(), wantRGBA.Bounds())
			}
			if bad := mismatch(got, wantRGBA); bad > 0.001 {
				t.Errorf("%s differs in %.2f%% of pixels", path, bad*100)
			}
		}
	}
}

func TestSVGTiming(t *testing.T) {
	rect := bdraw.Rect{W: 1, H: 1, Fill: "#fff"}
	doc := &bdraw.Document{Width: 1, Height: 1, Duration: 2, Timed: []bdraw.Element{
		{Shape: rect, Start: .75, End: 2, Blink: true},
		{Shape: rect, Start: .75, End: 2},
	}}
	data, err := SVG(doc)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"37.5%{opacity:1}62.5%{opacity:0}87.5%{opacity:1}",
		"37.5%{opacity:1}100%{opacity:1}",
	} {
		if !bytes.Contains(data, []byte(want)) {
			t.Errorf("missing visibility sequence %s", want)
		}
	}
	doc.Duration = .003
	doc.Timed = []bdraw.Element{{Shape: rect, Start: .001, End: .002}}
	data, err = SVG(doc)
	if err != nil || !bytes.Contains(data, []byte(" 0.003s step-end")) {
		t.Errorf("lost short animation duration: %v", err)
	}
}

func TestPointerShapes(t *testing.T) {
	rect := &bdraw.Rect{W: 32, H: 24, Fill: "#fff"}
	label := &bdraw.Text{Y: 16, Size: 14, Runs: []bdraw.Run{{Text: "A", Color: "#000"}}}
	doc := &bdraw.Document{Width: 32, Height: 24, Static: []bdraw.Shape{rect, label}}
	if doc.Text(false) != "A" {
		t.Error("missing font subset text")
	}
	if _, bottom := bdraw.Bounds(bdraw.Shift(rect, 0, 1)); bottom != 25 || rect.Y != 0 {
		t.Error("incorrect shifted bounds")
	}
	svg, err := StillSVG(doc, 0)
	if err != nil || !bytes.Contains(svg, []byte("<rect ")) || !bytes.Contains(svg, []byte(">A</tspan>")) {
		t.Errorf("missing SVG shapes: %v", err)
	}
	img, err := Frame(doc, 0, "#000")
	if err != nil {
		t.Fatal(err)
	}
	doc.Static = []bdraw.Shape{*rect, *label}
	want, err := Frame(doc, 0, "#000")
	if err != nil || !bytes.Equal(img.Pix, want.Pix) {
		t.Errorf("pointer shapes differ from values: %v", err)
	}
}

func TestConcurrentFrames(t *testing.T) {
	doc := &bdraw.Document{Width: 180, Height: 32, Background: "#fff",
		Static: []bdraw.Shape{bdraw.Text{X: 2, Y: 22, Size: 16, Runs: []bdraw.Run{
			{Text: "curved", Color: "#123"}, {Text: " letters", Color: "#456", Bold: true},
		}}},
	}
	want, err := Frame(doc, 0, doc.Background)
	if err != nil {
		t.Fatal(err)
	}
	for range 4 {
		t.Run("render", func(t *testing.T) {
			t.Parallel()
			got, err := Frame(doc, 0, doc.Background)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Error("concurrent render differs from serial render")
			}
		})
	}
}

func TestGIFDecimalLimit(t *testing.T) {
	doc := &bdraw.Document{Width: 1, Height: 1, Duration: math.Nextafter(500, 501)}
	if err := GIF(io.Discard, doc, 12, "#fff"); err != nil {
		t.Fatal(err)
	}
	doc.Duration = 500.000001
	if err := GIF(io.Discard, doc, 12, "#fff"); err == nil {
		t.Error("accepted more than 6000 frames")
	}
}

func TestSVGBlinkBudget(t *testing.T) {
	e := bdraw.Element{Shape: bdraw.Rect{W: 1, H: 1, Fill: "#fff"}, End: 10000, Blink: true}
	doc := &bdraw.Document{Width: 1, Height: 1, Duration: 600, Timed: []bdraw.Element{e, e}}
	if _, err := SVG(doc); err != nil {
		t.Fatal(err)
	}
	doc.Timed[1].Start = 1
	if _, err := SVG(doc); err == nil {
		t.Error("accepted too many distinct blink transitions")
	}
	doc.Duration = 10000
	doc.Timed = doc.Timed[:1]
	if _, err := SVG(doc); err == nil {
		t.Error("accepted unbounded blink expansion")
	}
}

func TestSVGClipBlink(t *testing.T) {
	doc := &bdraw.Document{Width: 1, Height: 1, Duration: 1, Timed: []bdraw.Element{
		{Shape: bdraw.Rect{W: 1, H: 1, Fill: "#fff"}, Start: -.75, End: 5, Blink: true},
	}}
	data, err := SVG(doc)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("0%{opacity:0}25%{opacity:1}75%{opacity:0}")) {
		t.Error("clipping the blink window changed its phase")
	}
}
