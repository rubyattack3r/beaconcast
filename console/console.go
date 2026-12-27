package console

import (
	"cmp"
	"fmt"
	"strconv"

	"github.com/rubyattack3r/beaconcast/draw"
	"github.com/rubyattack3r/beaconcast/scene"
	"github.com/rubyattack3r/beaconcast/timeline"
)

const (
	csFont       = 14.0
	csSmall      = 13.0
	csLine       = 20.0
	csPad        = 16.0
	csTitleH     = 34.0
	csRowH       = 24.0
	csTableH     = csRowH*2 + 18
	csSplitH     = 6.0
	csTabsH      = 30.0
	csConsolePad = 10.0
	csStatusH    = 24.0
	csInputH     = 32.0
	csMinWidth   = 1000.0
)

// consoleLine is one rendered console line and when it appears.
type consoleLine struct {
	runs  []draw.Run
	start float64
}

func (c palette) promptRuns(havoc bool, input string) []draw.Run {
	color := c.prompt
	if input != "" {
		color = c.echo
	}
	if havoc {
		if input == "" {
			return []draw.Run{run(">>> ", color)}
		}
		return []draw.Run{run(">>> ", color), run(input, c.text)}
	}
	return []draw.Run{{Text: "beacon", Color: color, Underline: true}, run("> "+input, color)}
}

func (c palette) consoleLines(sc *scene.Scene, tl *timeline.Timeline) []consoleLine {
	var lines []consoleLine
	havoc := sc.Theme == scene.ThemeHavocPro
	add := func(at float64, runs ...draw.Run) {
		if havoc {
			// Account for roundoff when adding fractional scene timings.
			seconds := int(at + 1e-9)
			stamp := fmt.Sprintf("%02d:%02d:%02d ", seconds/3600, seconds/60%60, seconds%60)
			runs = append([]draw.Run{run(stamp, c.timestamp)}, runs...)
		}
		lines = append(lines, consoleLine{runs, at})
	}
	for i, command := range sc.Commands {
		times := tl.Commands[i]
		add(times.Enter, c.promptRuns(havoc, command.Input)...)
		for j, event := range command.Events {
			at := times.Events[j]
			switch event.Kind {
			case scene.KindTask, scene.KindInfo:
				for _, line := range event.Lines() {
					add(at, run("[*] ", c.info), run(line, c.text))
				}
			case scene.KindCheckin:
				text := "host called home"
				if event.Bytes > 0 {
					text += fmt.Sprintf(", sent: %d bytes", event.Bytes)
				}
				add(at, run("[+] ", c.good), run(text, c.text))
			case scene.KindOutput:
				add(at, run("[+] ", c.good), run("received output:", c.text))
				for _, line := range event.Lines() {
					lines = append(lines, consoleLine{[]draw.Run{run(line, c.text)}, at})
				}
			case scene.KindError:
				for _, line := range event.Lines() {
					add(at, run("[-] ", c.bad), run(line, c.text))
				}
			}
		}
	}
	return lines
}

func layout(sc *scene.Scene, tl *timeline.Timeline) *draw.Document {
	c := paletteFor(sc)
	s := sc.Session
	table := newSessionTable(sc)
	lines := c.consoleLines(sc, tl)

	havoc := sc.Theme == scene.ThemeHavocPro
	prompt := c.promptRuns(havoc, "")
	// Measure the full prompt once to keep the cursor on the same pixel boundary.
	promptText := ""
	for _, r := range prompt {
		promptText += r.Text
	}
	promptWidth := draw.TextWidth(promptText, csFont)
	tab, tabX := sessionTab(s, havoc)
	titleMargin, statusX := csPad, 6.0
	if !havoc {
		titleMargin += 66 // Leave room for the window controls.
		statusX = csPad
	}
	status := statusRuns(c, s, havoc)
	statusWidth := 2 * statusX
	if !havoc {
		// The counter can display four characters after "last:" (42ms or 600s).
		statusWidth += draw.TextWidth("last:42ms", csSmall) + csPad
	}
	for _, r := range status {
		statusWidth += draw.TextWidth(r.Text, csSmall)
	}
	width := max(csMinWidth, table.width+csPad, statusWidth, draw.TextWidth(sc.Title, csSmall)+2*titleMargin,
		tabX+draw.TextWidth(tab, csSmall)+24+csPad)
	for _, line := range lines {
		total := 0.0
		for _, r := range line.runs {
			total += draw.TextWidth(r.Text, csFont)
		}
		width = max(width, total+2*csPad)
	}
	for _, command := range sc.Commands {
		width = max(width, draw.TextWidth(promptText+command.Input, csFont)+2*csPad+draw.Advance*csFont)
	}

	tabsTop := table.top + table.height + csSplitH
	consoleTop := tabsTop + csTabsH
	chromeH := consoleTop + csStatusH + csInputH
	rows := len(lines) + 1
	if fit := int((maxHeight(sc) - chromeH - 2*csConsolePad) / csLine); rows > fit {
		rows = max(fit, 1)
	}
	consoleH := float64(rows)*csLine + 2*csConsolePad
	statusTop := consoleTop + consoleH
	inputTop := statusTop + csStatusH
	height := inputTop + csInputH

	static := []draw.Shape{
		draw.Rect{W: width, H: height, Fill: c.window, Radius: 10},
	}
	if havoc {
		static = append(static, table.toolbar(c, width)...)
	} else {
		static = append(static, windowDots(17)...)
	}
	if sc.Title != "" {
		static = append(static, draw.Text{X: width / 2, Y: 22, Size: csSmall, Anchor: draw.AnchorMiddle, Runs: []draw.Run{run(sc.Title, c.title)}})
	}
	tableShapes, counter := table.draw(c, width, tl)
	static = append(static, tableShapes...)
	static = append(static,
		draw.Rect{Y: tabsTop - csSplitH, W: width, H: csSplitH, Fill: c.split},
		draw.Rect{Y: tabsTop, W: width, H: csTabsH, Fill: c.tabsBG},
	)
	if havoc {
		static = append(static, draw.Rect{Y: tabsTop - csSplitH + 1, W: width, H: csSplitH - 1, Fill: c.tabsBG},
			draw.Rect{X: width/2 - 9, Y: tabsTop - 4, W: 18, H: 2, Fill: c.tabIdleText})
	} else {
		idleTab := "Event Log  X"
		static = append(static,
			draw.Rect{X: csPad - 8, Y: tabsTop + 4, W: draw.TextWidth(idleTab, csSmall) + 24, H: csTabsH - 4, Fill: c.tabIdle, Radius: 4, Corners: draw.TopLeft | draw.TopRight},
			label(csPad+4, tabsTop+20, csSmall, c.tabIdleText, idleTab),
		)
	}
	sessionBG, sessionFG := c.tabActive, c.tabText
	if havoc && table.light {
		sessionBG, sessionFG = c.console, c.text
	}
	static = append(static,
		draw.Rect{X: tabX, Y: tabsTop + 4, W: draw.TextWidth(tab, csSmall) + 24, H: csTabsH - 4, Fill: sessionBG, Radius: 4, Corners: draw.TopLeft | draw.TopRight},
		label(tabX+12, tabsTop+20, csSmall, sessionFG, tab),
		draw.Rect{Y: consoleTop, W: width, H: consoleH, Fill: c.console},
		draw.Rect{Y: statusTop, W: width, H: csStatusH, Fill: c.statusBG},
		draw.Text{X: statusX, Y: statusTop + 17, Size: csSmall, Runs: status},
	)
	if havoc {
		static = append(static, draw.Rect{X: 6, Y: inputTop + 2, W: width - 12, H: csInputH - 6, Fill: c.input, Stroke: c.split, StrokeWidth: 1, Radius: 2})
	} else {
		static = append(static, draw.Rect{Y: inputTop, W: width, H: csInputH, Fill: c.input, Radius: 10, Corners: draw.BottomLeft | draw.BottomRight})
	}
	baseline := inputTop + csInputH/2 + 5
	static = append(static, draw.Text{X: csPad, Y: baseline, Size: csFont, Runs: prompt})

	in := input{
		X: csPad + promptWidth, Baseline: baseline, Size: csFont, Color: c.inputText,
		Cursor: func(x float64) draw.Rect {
			return draw.Rect{X: x, Y: inputTop + 8, W: draw.Advance * csFont, H: csInputH - 16, Fill: c.cursor}
		},
	}
	idle := draw.Element{Shape: in.Cursor(in.X), Blink: true}
	if havoc {
		idle = draw.Element{Shape: label(in.X, baseline, csFont, c.prompt, "Enter Command...")}
	}
	timed := idleInput(tl, idle)
	for i, command := range sc.Commands {
		timed = append(timed, in.typing(command.Input, tl.Commands[i])...)
	}
	var console []draw.Element
	for i, line := range lines {
		y := consoleTop + csConsolePad + float64(i)*csLine + 15
		console = append(console, draw.Element{
			Shape: draw.Text{X: csPad, Y: y, Size: csFont, Runs: line.runs},
			Start: line.start, End: tl.Duration,
		})
	}
	timed = append(timed, scroll(console, consoleTop+csConsolePad, float64(rows)*csLine, csLine, tl.Duration)...)
	if !havoc {
		timed = append(timed, lastCheckin(tl, width-csPad, statusTop+17, csSmall, draw.AnchorEnd, c.statusText, func(seconds int) string {
			return "last:" + lastLabel(seconds)
		})...)
	}
	timed = append(timed, counter...)
	return &draw.Document{Width: width, Height: height, Duration: tl.Duration, Background: c.page, Static: static, Timed: timed}
}

func sessionTab(s scene.Session, havoc bool) (string, float64) {
	if !havoc {
		return fmt.Sprintf("Beacon %s@%d  X", s.Internal, s.PID), csPad + 118
	}
	id := cmp.Or(s.Extra["session_id"], strconv.Itoa(s.PID))
	domain := cmp.Or(s.Extra["domain"], s.Computer)
	return fmt.Sprintf(">_  [%s] %s\\%s  X", id, s.User, domain), csPad - 8
}

func statusRuns(c palette, s scene.Session, havoc bool) []draw.Run {
	if havoc {
		host := s.Computer
		if domain := s.Extra["domain"]; domain != "" {
			host += " (" + domain + ")"
		}
		return []draw.Run{run(fmt.Sprintf("[%s] - %s : %d (%s) | %s", host, s.Process, s.PID, s.Arch, s.User), c.statusText)}
	}
	text := fmt.Sprintf(" - %s |  %s | %d - %s", s.Arch, s.User, s.PID, s.Arch)
	if s.Note != "" {
		text += "  | Note: " + s.Note
	}
	return []draw.Run{run("["+s.Computer+"]", c.statusAccent), run(text, c.statusText)}
}

// lastLabel formats the time since the last check-in: a short round-trip
// time right after a check-in, then whole seconds.
func lastLabel(seconds int) string {
	if seconds == 0 {
		return "42ms"
	}
	return fmt.Sprintf("%ds", seconds)
}
