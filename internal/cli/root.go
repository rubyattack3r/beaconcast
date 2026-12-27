package cli

import (
	"bytes"
	"fmt"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/rubyattack3r/beaconcast"
	"github.com/rubyattack3r/beaconcast/console"
	"github.com/rubyattack3r/beaconcast/draw"
	"github.com/rubyattack3r/beaconcast/render"
	"github.com/rubyattack3r/beaconcast/scene"
	"github.com/spf13/cobra"
)

// New returns the root beaconcast command.
func New(version string) *cobra.Command {
	if version == "" {
		version = "dev"
	}
	root := &cobra.Command{
		Use:           "beaconcast",
		Short:         "Render scripted console demos as animated SVG and GIF",
		SilenceErrors: true,
		SilenceUsage:  true,
		Version:       version,
		Args:          cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			return command.Help()
		},
	}
	root.SetVersionTemplate("beaconcast {{.Version}}\n")
	root.AddCommand(newRenderCommand())
	root.AddCommand(newFrameCommand())
	root.AddCommand(newSceneCommand())
	return root
}

func (flags *layoutFlags) backgroundFor(doc *draw.Document) draw.Color {
	if flags.background != "" {
		return draw.Color(flags.background)
	}
	return doc.Background
}

type layoutFlags struct {
	overrides  beaconcast.Overrides
	background string
}

func (flags *layoutFlags) register(command *cobra.Command) {
	registerOverrides(command, &flags.overrides)
	command.Flags().StringVar(&flags.background, "background", "", "corner background color for PNG or GIF (defaults to the theme and mode)")
}

func registerOverrides(command *cobra.Command, overrides *beaconcast.Overrides) {
	command.Flags().StringVar(&overrides.Theme, "theme", "", "override the scene theme (beacon or havoc-pro)")
	command.Flags().StringVar(&overrides.Mode, "mode", "", "override the scene color mode (dark or light)")
}

func newRenderCommand() *cobra.Command {
	var flags layoutFlags
	var svgPath, gifPath string
	var fps int
	command := &cobra.Command{
		Use:   "render SCENE.toml",
		Short: "Write an animated SVG and a GIF for a scene",
		Args:  cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			path := arguments[0]
			doc, err := beaconcast.Load(path, flags.overrides)
			if err != nil {
				return err
			}
			stem := strings.TrimSuffix(path, filepath.Ext(path))
			if svgPath == "" {
				svgPath = stem + ".svg"
			}
			if gifPath == "" {
				gifPath = stem + ".gif"
			}
			var outputs []outputFile
			if svgPath != "-" {
				data, err := render.SVG(doc)
				if err != nil {
					return err
				}
				outputs = append(outputs, outputFile{svgPath, data})
			}
			if gifPath != "-" {
				var buffer bytes.Buffer
				if err := render.GIF(&buffer, doc, fps, flags.backgroundFor(doc)); err != nil {
					return err
				}
				outputs = append(outputs, outputFile{gifPath, buffer.Bytes()})
			}
			return writeOutputs(command.OutOrStdout(), path, outputs...)
		},
	}
	flags.register(command)
	command.Flags().StringVar(&svgPath, "svg", "", `SVG output path (default: SCENE.svg; "-" to skip)`)
	command.Flags().StringVar(&gifPath, "gif", "", `GIF output path (default: SCENE.gif; "-" to skip)`)
	command.Flags().IntVar(&fps, "fps", 12, "GIF frames per second")
	return command
}

func newFrameCommand() *cobra.Command {
	var flags layoutFlags
	var at float64
	var outputPath string
	command := &cobra.Command{
		Use:   "frame SCENE.toml",
		Short: "Write one still frame of a scene as PNG or SVG",
		Args:  cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			path := arguments[0]
			doc, err := beaconcast.Load(path, flags.overrides)
			if err != nil {
				return err
			}
			t := math.Nextafter(doc.Duration, 0)
			if at != -1 {
				if !(at >= 0 && at < doc.Duration) {
					return fmt.Errorf("--at must be -1 or between 0 and %gs (exclusive end)", doc.Duration)
				}
				t = at
			}
			if outputPath == "" {
				outputPath = strings.TrimSuffix(path, filepath.Ext(path)) + ".png"
			}
			var data []byte
			if strings.EqualFold(filepath.Ext(outputPath), ".svg") {
				if data, err = render.StillSVG(doc, t); err != nil {
					return err
				}
			} else {
				img, err := render.Frame(doc, t, flags.backgroundFor(doc))
				if err != nil {
					return err
				}
				var buffer bytes.Buffer
				if err := png.Encode(&buffer, img); err != nil {
					return err
				}
				data = buffer.Bytes()
			}
			return writeOutputs(command.OutOrStdout(), path, outputFile{outputPath, data})
		},
	}
	flags.register(command)
	command.Flags().Float64Var(&at, "at", -1, "time in seconds (-1 selects the final frame)")
	command.Flags().StringVarP(&outputPath, "output", "o", "", "output path; .svg writes a still SVG (default: SCENE.png)")
	return command
}

func newSceneCommand() *cobra.Command {
	command := &cobra.Command{Use: "scene", Short: "Check scene files", Args: cobra.NoArgs}
	command.AddCommand(newSceneValidateCommand())
	return command
}

func newSceneValidateCommand() *cobra.Command {
	var overrides beaconcast.Overrides
	command := &cobra.Command{
		Use:   "validate SCENE.toml",
		Short: "Validate a scene and check its layout dimensions",
		Args:  cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			path := arguments[0]
			sc, err := scene.Load(path)
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			if err := overrides.Apply(sc); err != nil {
				return err
			}
			doc, err := console.Build(sc)
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			events := 0
			for _, c := range sc.Commands {
				events += len(c.Events)
			}
			_, err = fmt.Fprintf(command.OutOrStdout(), "%s: %d commands, %d events, %.1fs loop, %.0fx%.0f\n",
				path, len(sc.Commands), events, doc.Duration, doc.Width, doc.Height)
			return err
		},
	}
	registerOverrides(command, &overrides)
	return command
}

type outputFile struct {
	path string
	data []byte
}

// Open without truncating so the filesystem resolves aliases before we
// compare identities. Write through those same handles after all checks.
func writeOutputs(w io.Writer, scenePath string, outputs ...outputFile) error {
	input, err := os.Stat(scenePath)
	if err != nil {
		return err
	}
	seen := []os.FileInfo{input}
	files := make([]*os.File, len(outputs))
	for i, out := range outputs {
		f, err := os.OpenFile(out.path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		created := err == nil
		if os.IsExist(err) {
			f, err = os.OpenFile(out.path, os.O_WRONLY, 0)
		}
		if err != nil {
			return err
		}
		files[i] = f
		defer func() {
			if files[i] != nil {
				_ = f.Close()
				if created {
					_ = os.Remove(out.path)
				}
			}
		}()
		info, err := f.Stat()
		if err != nil {
			return err
		}
		for _, other := range seen {
			if os.SameFile(info, other) {
				return fmt.Errorf("output %q must differ from the scene and other outputs", out.path)
			}
		}
		seen = append(seen, info)
	}
	for i, f := range files {
		if err := f.Truncate(0); err != nil {
			return err
		}
		n, err := f.Write(outputs[i].data)
		if err != nil {
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
		files[i] = nil
		if _, err := fmt.Fprintf(w, "%s\t%d bytes\n", outputs[i].path, n); err != nil {
			return err
		}
	}
	return nil
}
