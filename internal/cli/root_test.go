package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sceneText = `
[[command]]
input = "whoami"
  [[command.event]]
  at = 0.5
  kind = "output"
  text = "contoso\\alice"
`

func execute(t *testing.T, arguments ...string) (string, error) {
	t.Helper()
	command := New("test")
	var output bytes.Buffer
	command.SetOut(&output)
	command.SetErr(&output)
	command.SetArgs(arguments)
	err := command.Execute()
	return output.String(), err
}

func writeScene(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "demo.toml")
	if err := os.WriteFile(path, []byte(sceneText), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestVersion(t *testing.T) {
	output, err := execute(t, "--version")
	if err != nil || output != "beaconcast test\n" {
		t.Fatalf("version = %q, %v", output, err)
	}
}

func TestRenderWritesDefaultOutputs(t *testing.T) {
	previous := map[string][]byte{}
	for _, mode := range []string{"dark", "light"} {
		path := writeScene(t)
		if _, err := execute(t, "render", "--fps", "4", "--mode", mode, path); err != nil {
			t.Fatalf("%s: %v", mode, err)
		}
		for _, extension := range []string{".svg", ".gif"} {
			data, err := os.ReadFile(strings.TrimSuffix(path, ".toml") + extension)
			if err != nil || len(data) == 0 {
				t.Fatalf("%s: missing %s output: %v", mode, extension, err)
			}
			if bytes.Equal(previous[extension], data) {
				t.Errorf("%s output did not change with --mode", extension)
			}
			previous[extension] = data
		}
	}
}

func TestRenderSkipsOutputs(t *testing.T) {
	path := writeScene(t)
	if _, err := execute(t, "render", "--gif", "-", path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(strings.TrimSuffix(path, ".toml") + ".gif"); !os.IsNotExist(err) {
		t.Fatalf("GIF written despite --gif -: %v", err)
	}
}

func TestFrameFormats(t *testing.T) {
	path := writeScene(t)
	dir := filepath.Dir(path)
	if _, err := execute(t, "frame", "--at", "1", "-o", filepath.Join(dir, "f.png"), path); err != nil {
		t.Fatal(err)
	}
	if _, err := execute(t, "frame", "-o", filepath.Join(dir, "f.svg"), path); err != nil {
		t.Fatal(err)
	}
	png, _ := os.ReadFile(filepath.Join(dir, "f.png"))
	svg, _ := os.ReadFile(filepath.Join(dir, "f.svg"))
	if !bytes.HasPrefix(png, []byte("\x89PNG")) || !bytes.HasPrefix(svg, []byte("<svg")) {
		t.Fatal("frame outputs have the wrong format")
	}
}

func TestSceneValidate(t *testing.T) {
	output, err := execute(t, "scene", "validate", writeScene(t))
	if err != nil || !strings.Contains(output, "1 commands, 1 events") {
		t.Fatalf("validate = %q, %v", output, err)
	}
	bad := filepath.Join(t.TempDir(), "bad.toml")
	if err := os.WriteFile(bad, []byte("[[command]]\ninput = \"x\"\ncolour = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := execute(t, "scene", "validate", bad); err == nil || !strings.Contains(err.Error(), "colour") {
		t.Fatalf("expected unknown key error, got %v", err)
	}
}

func TestUnknownMode(t *testing.T) {
	if _, err := execute(t, "render", "--mode", "dim", writeScene(t)); err == nil || !strings.Contains(err.Error(), "light") {
		t.Fatalf("expected mode error, got %v", err)
	}
}

func TestThemeFlag(t *testing.T) {
	path := writeScene(t)
	for _, args := range [][]string{{"render", "--gif", "-", "--svg", "-"}, {"frame"}, {"scene", "validate"}} {
		if _, err := execute(t, append(args, "--theme", "havoc-pro", path)...); err != nil {
			t.Fatal(err)
		}
		if _, err := execute(t, append(args, "--theme", "unknown", path)...); err == nil || !strings.Contains(err.Error(), "theme") {
			t.Fatalf("expected theme error, got %v", err)
		}
	}
}

func TestThemeOverrideChangesFrame(t *testing.T) {
	dir := t.TempDir()
	path, output := filepath.Join(dir, "scene.toml"), filepath.Join(dir, "frame.svg")
	frame := func(theme, override string) []byte {
		t.Helper()
		if err := os.WriteFile(path, []byte(`theme = "`+theme+`"
mode = "light"
`+sceneText), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := execute(t, "frame", "--theme", override, "-o", output, path); err != nil {
			t.Fatal(err)
		}
		svg, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		return svg
	}
	beacon, havoc := frame("beacon", ""), frame("havoc-pro", "")
	if bytes.Equal(beacon, havoc) || !bytes.Equal(frame("beacon", "havoc-pro"), havoc) || !bytes.Equal(frame("havoc-pro", "beacon"), beacon) {
		t.Fatal("theme override must match the corresponding light-mode scene")
	}
}

func TestFrameTime(t *testing.T) {
	path := writeScene(t)
	scene := "[timing]\nstart=0\ntype_interval=0\nafter_typing=0\nbetween=0\nhold=0.003\n" + sceneText
	if err := os.WriteFile(path, []byte(scene), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(filepath.Dir(path), "final.svg")
	for _, at := range []string{"-2", "NaN", "+Inf", "-Inf", "0.503", "999"} {
		if _, err := execute(t, "frame", "--at", at, "-o", out, path); err == nil || !strings.Contains(err.Error(), "--at") {
			t.Errorf("--at %s: got %v", at, err)
		}
	}
	if _, err := execute(t, "frame", "--at", "-1", "-o", out, path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil || !bytes.Contains(data, []byte("contoso")) {
		t.Fatalf("final frame missing output: %v", err)
	}
}

func TestOutputCollisions(t *testing.T) {
	path := writeScene(t)
	out := filepath.Join(filepath.Dir(path), "out.svg")
	for _, args := range [][]string{
		{"render", "--svg", out, "--gif", path, path},
		{"render", "--svg", out, "--gif", out, path},
		{"frame", "-o", path, path},
	} {
		if _, err := execute(t, args...); err == nil {
			t.Errorf("%q: expected path conflict", args)
		}
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != sceneText {
		t.Errorf("scene changed: %v", err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("output created before path validation: %v", err)
	}
}

func TestOutputAliases(t *testing.T) {
	for name, link := range map[string]func(string, string) error{"hardlink": os.Link, "symlink": os.Symlink} {
		t.Run(name, func(t *testing.T) {
			path := writeScene(t)
			alias := filepath.Join(filepath.Dir(path), "alias.svg")
			if err := link(path, alias); err != nil {
				t.Skip(err)
			}
			if _, err := execute(t, "render", "--svg", alias, "--gif", "-", path); err == nil {
				t.Error("accepted scene alias")
			}
			if _, err := execute(t, "render", "--svg", alias, "--gif", path, writeScene(t)); err == nil {
				t.Error("accepted two outputs for the same file")
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != sceneText {
				t.Errorf("scene changed: %v", err)
			}
		})
	}
}

func TestNewOutputAliases(t *testing.T) {
	path := writeScene(t)
	dir := filepath.Dir(path)
	check := func(t *testing.T, first, second string) {
		t.Helper()
		if _, err := execute(t, "render", "--svg", first, "--gif", second, path); err == nil {
			t.Fatal("accepted aliases for one output")
		}
		if _, err := os.Stat(first); !os.IsNotExist(err) {
			t.Errorf("left output after rejection: %v", err)
		}
	}
	t.Run("parent through symlink", func(t *testing.T) {
		child := filepath.Join(dir, "actual", "child")
		if err := os.MkdirAll(child, 0o755); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(dir, "link")
		if err := os.Symlink(child, link); err != nil {
			t.Skip(err)
		}
		alias := link + "/../out"
		a, err := os.Stat(link + "/..")
		if err != nil {
			t.Fatal(err)
		}
		b, err := os.Stat(filepath.Dir(child))
		if err != nil {
			t.Fatal(err)
		}
		if !os.SameFile(a, b) {
			t.Skip("filesystem resolves parent lexically")
		}
		check(t, filepath.Join(dir, "actual", "out"), alias)
	})
	for name, pair := range map[string][2]string{
		"unicode": {"café", "cafe\u0301"},
		"case":    {"out.svg", "OUT.SVG"},
	} {
		t.Run(name, func(t *testing.T) {
			first, second := filepath.Join(dir, pair[0]), filepath.Join(dir, pair[1])
			if err := os.WriteFile(first, nil, 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := os.Stat(second)
			if err := os.Remove(first); err != nil {
				t.Fatal(err)
			}
			if os.IsNotExist(err) {
				if _, err := execute(t, "render", "--svg", first, "--gif", second, path); err != nil {
					t.Fatalf("distinct output names rejected: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			check(t, first, second)
		})
	}
}
