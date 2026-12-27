package console

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/rubyattack3r/beaconcast/draw"
	"github.com/rubyattack3r/beaconcast/scene"
	"github.com/rubyattack3r/beaconcast/timeline"
)

func load(t *testing.T) *scene.Scene {
	t.Helper()
	sc, err := scene.Load("../examples/situational-awareness.toml")
	if err != nil {
		t.Fatal(err)
	}
	return sc
}

func TestStaysInBounds(t *testing.T) {
	for _, theme := range []string{scene.ThemeBeacon, scene.ThemeHavocPro} {
		t.Run(theme, func(t *testing.T) {
			checkBounds(t, theme)
		})
	}
}

func checkBounds(t *testing.T, theme string) {
	t.Helper()
	sc := load(t)
	sc.Theme = theme
	for _, mode := range []string{scene.ModeDark, scene.ModeLight} {
		sc.Mode = mode
		doc, err := Build(sc)
		if err != nil {
			t.Fatalf("%s: %v", mode, err)
		}
		check := func(shape draw.Shape) {
			switch s := shape.(type) {
			case draw.Rect:
				if s.X < 0 || s.Y < 0 || s.X+s.W > doc.Width+0.01 || s.Y+s.H > doc.Height+0.01 {
					t.Errorf("%s: rect outside window: %+v", mode, s)
				}
			case draw.Text:
				width := 0.0
				for _, r := range s.Runs {
					width += float64(utf8.RuneCountInString(r.Text)) * draw.Advance * s.Size
				}
				left := s.X
				switch s.Anchor {
				case draw.AnchorMiddle:
					left -= width / 2
				case draw.AnchorEnd:
					left -= width
				}
				if left < 0 || left+width > doc.Width || s.Y > doc.Height {
					t.Errorf("%s: text outside window: %+v", mode, s)
				}
			}
		}
		for _, shape := range doc.Static {
			check(shape)
		}
		for _, element := range doc.Timed {
			check(element.Shape)
			if element.Start < 0 || element.End > doc.Duration+1e-9 || element.End < element.Start {
				t.Errorf("%s: bad window %v-%v", mode, element.Start, element.End)
			}
		}
		if doc.Background == "" {
			t.Errorf("%s: no background color", mode)
		}
	}
}

func TestScrollKeepsNewestContentInView(t *testing.T) {
	var elements []draw.Element
	for i := 0; i < 10; i++ {
		y := 100 + float64(i)*20 + 15
		elements = append(elements, draw.Element{Shape: draw.Text{Y: y, Size: 14, Runs: []draw.Run{{Text: fmt.Sprint(i)}}}, Start: float64(i), End: 20})
	}
	scrolled := scroll(elements, 100, 100, 20, 20)
	visibleAt := func(t float64) []draw.Text {
		var rows []draw.Text
		for _, e := range scrolled {
			if e.Visible(t) {
				rows = append(rows, e.Shape.(draw.Text))
			}
		}
		return rows
	}
	if got := visibleAt(3.5); len(got) != 4 || got[0].Y != 115 {
		t.Fatalf("before overflow: %v", got)
	}
	got := visibleAt(15)
	if len(got) != 5 {
		t.Fatalf("after overflow: %d rows visible, want 5: %v", len(got), got)
	}
	for i, row := range got {
		if row.Runs[0].Text != fmt.Sprint(i+5) || row.Y != 115+float64(i)*20 {
			t.Errorf("wrong content or position at row %d: %+v", i, row)
		}
	}
}

func TestHeightCapsDocuments(t *testing.T) {
	sc := load(t)
	sc.Title = "Demo"
	for _, theme := range []string{scene.ThemeBeacon, scene.ThemeHavocPro} {
		sc.Theme = theme
		for _, height := range []float64{0, scene.MinHeight, 480} {
			sc.Height = height
			doc, err := Build(sc)
			if err != nil {
				t.Fatal(err)
			}
			limit := height
			if limit == 0 {
				limit = DefaultHeight
			}
			if doc.Height > limit {
				t.Errorf("%s height %v exceeds %v", theme, doc.Height, limit)
			}
		}
	}
}

func TestCustomColumns(t *testing.T) {
	sc, err := scene.Parse(`
[session]
columns = ["user", "computer", "sleep", "last"]
extra = { sleep = "60s 10%" }

[[command]]
input = "sleep 60 10"
`)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := Build(sc)
	if err != nil {
		t.Fatal(err)
	}
	var text strings.Builder
	for _, shape := range doc.Static {
		if s, ok := shape.(draw.Text); ok {
			for _, r := range s.Runs {
				text.WriteString(r.Text + "|")
			}
		}
	}
	got := text.String()
	for _, want := range []string{"sleep|", "60s 10%|", "computer|"} {
		if !strings.Contains(got, want) {
			t.Errorf("session table lacks %q: %s", want, got)
		}
	}
	if strings.Contains(got, "listener|") {
		t.Errorf("session table shows an unlisted column: %s", got)
	}
}

func TestPaletteContrast(t *testing.T) {
	linear := func(channel uint8) float64 {
		v := float64(channel) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	luminance := func(c draw.Color) float64 {
		var r, g, b uint8
		if _, err := fmt.Sscanf(string(c), "#%02x%02x%02x", &r, &g, &b); err != nil {
			t.Fatal(err)
		}
		return .2126*linear(r) + .7152*linear(g) + .0722*linear(b)
	}

	for name, c := range map[string]palette{"dark": csDark, "light": csLight, "havoc-dark": havocDark, "havoc-light": havocLight} {
		check := func(what string, fg, bg draw.Color, minimum float64) {
			t.Helper()
			a, b := luminance(fg), luminance(bg)
			if ratio := (max(a, b) + 0.05) / (min(a, b) + 0.05); ratio < minimum {
				t.Errorf("%s %s: contrast %.2f:1 below %.1f:1", name, what, ratio, minimum)
			}
		}
		for _, pair := range []struct {
			what   string
			fg, bg draw.Color
		}{
			{"text", c.text, c.console}, {"echo", c.echo, c.console},
			{"info", c.info, c.console}, {"success", c.good, c.console}, {"error", c.bad, c.console},
			{"prompt", c.prompt, c.input}, {"typed input", c.inputText, c.input},
			{"status", c.statusText, c.statusBG}, {"computer", c.statusAccent, c.statusBG},
			{"selected tab", c.tabText, c.tabActive}, {"other tab", c.tabIdleText, c.tabIdle},
			{"heading", c.tableHeadText, c.tableHead}, {"session", c.rowText, c.row}, {"title", c.title, c.window},
		} {
			check(pair.what, pair.fg, pair.bg, 4.5)
		}
		check("cursor", c.cursor, c.input, 3)
		if c.timestamp != "" {
			check("timestamp", c.timestamp, c.console, 4.5)
			check("toolbar", c.tabIdleText, c.tableBG, 4.5)
			check("counts", c.rowText, c.tableBG, 4.5)
		}
		if name == "havoc-light" {
			check("actions", c.tableHeadText, c.tableBG, 4.5)
			check("selection marker", c.icon, c.row, 3)
			check("view underline", c.icon, c.tabActive, 3)
			check("session tab boundary", c.console, c.tabsBG, 3)
			if c.row == c.tableHead || c.row == c.tableBG {
				t.Error("selected row must have a distinct fill")
			}
		}
	}
}

func TestLongWindowLabels(t *testing.T) {
	for _, theme := range []string{scene.ThemeBeacon, scene.ThemeHavocPro} {
		fields := []string{"title", "user", "computer"}
		if theme == scene.ThemeHavocPro {
			fields = append(fields, "process")
		} else {
			fields = append(fields, "note", "internal")
		}
		for _, field := range fields {
			t.Run(theme+"/"+field, func(t *testing.T) {
				sc := load(t)
				sc.Theme = theme
				sc.Session.Columns = []string{"pid"}
				dest := map[string]*string{"title": &sc.Title, "process": &sc.Session.Process, "computer": &sc.Session.Computer, "note": &sc.Session.Note,
					"user": &sc.Session.User, "internal": &sc.Session.Internal}[field]
				*dest = strings.Repeat("x", 150)
				doc, err := Build(sc)
				if err != nil || doc.Width < draw.TextWidth(*dest, csSmall) {
					t.Fatalf("long %s does not fit: %v", field, err)
				}
				*dest = strings.Repeat("x", 600)
				if _, err := Build(sc); err == nil {
					t.Fatalf("accepted %s wider than MaxSize", field)
				}
			})
		}
	}
}

func TestHavocElapsedSeconds(t *testing.T) {
	sc := load(t)
	sc.Theme = scene.ThemeHavocPro
	sc.Commands = []scene.Command{{Input: "x"}}
	for _, tc := range []struct {
		delay float64
		want  string
	}{{0.1, "00:00:01 "}, {0.099, "00:00:00 "}} {
		sc.Timing = scene.Timing{Start: 0.2, TypeInterval: 0.7, AfterTyping: tc.delay, Speed: 1}
		got := paletteFor(sc).consoleLines(sc, timeline.Build(sc))[0].runs[0].Text
		if got != tc.want {
			t.Errorf("delay %g: got %q, want %q", tc.delay, got, tc.want)
		}
	}
}

func TestHavocFooter(t *testing.T) {
	sc := load(t)
	sc.Theme = scene.ThemeHavocPro
	first := timeline.Build(sc).Commands[0]
	for _, tc := range []struct{ domain, host string }{{"", "WKS01"}, {"example.test", "WKS01 (example.test)"}} {
		sc.Session.Extra = map[string]string{"domain": tc.domain}
		doc, err := Build(sc)
		if err != nil {
			t.Fatal(err)
		}
		for at, idle := range map[float64]bool{0: true, first.TypeStart: false, first.Enter: true} {
			var text strings.Builder
			for _, shape := range doc.At(at) {
				if label, ok := shape.(draw.Text); ok {
					for _, r := range label.Runs {
						text.WriteString(r.Text)
					}
				}
			}
			got := text.String()
			if !strings.Contains(got, "["+tc.host+"] - rundll32.exe : 4120 (x64) | alice") || strings.Contains(got, "last:") {
				t.Errorf("unexpected footer for %q at %v", tc.host, at)
			}
			if strings.Contains(got, "Enter Command...") != idle {
				t.Errorf("at %v: want idle=%v", at, idle)
			}
		}
	}
}

func TestHavocSessionTable(t *testing.T) {
	for _, tc := range []struct{ columns, want string }{
		{"", "Listener User Host Domain Process Pid Arch System Last"},
		{`columns = ["last","computer","system"]`, "Last Host System"},
		{`columns = ["external","internal","listener","user","computer","note","process","pid","arch","last"]`, "External Internal Listener User Host Note Process Pid Arch Last"},
	} {
		sc, err := scene.Parse("[session]\n" + tc.columns + `
extra = {system="Demo OS", domain="lab", session_id="demo"}
[[command]]
input = "demo"
`)
		if err != nil {
			t.Fatal(err)
		}
		sc.Theme = scene.ThemeHavocPro
		doc, err := Build(sc)
		if err != nil {
			t.Fatal(err)
		}
		var headings []string
		var lastX float64
		for _, shape := range doc.Static {
			txt, ok := shape.(draw.Text)
			if !ok || txt.Anchor != draw.AnchorMiddle {
				continue
			}
			if txt.Runs[0].Color == havocDark.tableHeadText {
				headings = append(headings, txt.Runs[0].Text)
				if txt.Runs[0].Text == "Last" {
					lastX = txt.X
				}
			}
		}
		if got := strings.Join(headings, " "); got != tc.want {
			t.Errorf("headings = %q, want %q", got, tc.want)
		}
		aligned := false
		for _, e := range doc.Timed {
			if txt, ok := e.Shape.(draw.Text); ok && txt.Anchor == draw.AnchorMiddle && txt.X == lastX && txt.Runs[0].Text == "42ms" {
				aligned = true
			}
		}
		if !aligned {
			t.Error("missing centered last counter")
		}
	}
}
