package console

import (
	"math"
	"strconv"
	"strings"

	"github.com/rubyattack3r/beaconcast/draw"
	"github.com/rubyattack3r/beaconcast/scene"
	"github.com/rubyattack3r/beaconcast/timeline"
)

const havocViewHeight = 26

type sessionTable struct {
	columns            []column
	top, height, width float64
	havoc, light       bool
}

type column struct {
	key, heading string
	width        float64
	value        string
}

// csMinWidths keeps the default table's familiar proportions.
var csMinWidths = map[string]float64{
	"external": 120, "internal": 110, "listener": 86, "user": 80, "computer": 92,
	"note": 112, "process": 130, "pid": 64, "arch": 56, "last": 80,
}

// sessionColumns returns the session table columns in scene order. Known
// columns show session values; any other column shows its [session.extra]
// value. The "last" column is filled in over time.
func sessionColumns(s scene.Session, havoc bool) []column {
	values := map[string]string{
		"external": s.External, "internal": s.Internal, "listener": s.Listener,
		"user": s.User, "computer": s.Computer, "note": s.Note,
		"process": s.Process, "pid": strconv.Itoa(s.PID), "arch": s.Arch,
	}
	var columns []column
	keys := s.Columns
	if havoc && s.UsesDefaultColumns() {
		keys = []string{"listener", "user", "computer", "domain", "process", "pid", "arch", "system", "last"}
	}
	for _, key := range keys {
		value, known := values[key]
		if !known {
			value = s.Extra[key]
		}
		heading := key
		if havoc && key == "computer" {
			heading = "Host"
		} else if havoc && (known || key == "last" || key == "domain" || key == "system") {
			heading = strings.ToUpper(key[:1]) + key[1:]
		} else if key == "internal" {
			heading += " \u25b2" // the client sorts sessions by internal address
		}
		minimum := csMinWidths[key]
		if havoc {
			minimum = 80
		}
		width := max(minimum, draw.TextWidth(heading, csSmall)+24, draw.TextWidth(value, csSmall)+24)
		if key == "last" {
			value = ""
		}
		columns = append(columns, column{key, heading, width, value})
	}
	return columns
}

func newSessionTable(sc *scene.Scene) sessionTable {
	havoc := sc.Theme == scene.ThemeHavocPro
	columns := sessionColumns(sc.Session, havoc)
	width := csPad + 8
	for _, col := range columns {
		width += col.width
	}
	tableH := csTableH
	tableTop := csTitleH
	if havoc {
		tableTop += havocViewHeight
		if sc.Title != "" {
			tableTop += csTitleH
		}
		// Let compact windows keep space for the transcript.
		available := maxHeight(sc) - tableTop - csSplitH - csTabsH - csStatusH - csInputH - 2*csConsolePad
		tableH = max(csTableH, min(206, math.Floor(maxHeight(sc)/4), available-5*csLine))
	}

	return sessionTable{columns: columns, top: tableTop, height: tableH, width: width, havoc: havoc, light: sc.Mode == scene.ModeLight}
}

func (t sessionTable) toolbar(c palette, width float64) []draw.Shape {
	viewTop := t.top - havocViewHeight
	var static []draw.Shape
	toolbarY := viewTop - csTitleH + 6
	control := func(x, y, w float64, text string, bg, fg draw.Color) {
		static = append(static, draw.Rect{X: x, Y: y, W: w, H: 22, Fill: bg, Stroke: c.split, StrokeWidth: 1},
			label(x+9, y+16, csSmall, fg, text))
	}
	countText, actionBG, actionText, underline := c.rowText, c.tabActive, c.tabText, c.tabText
	if t.light {
		countText, actionBG, actionText, underline = c.tableHeadText, c.tableBG, c.tableHeadText, c.icon
	}
	control(8, toolbarY, 100, "Targets: 1", c.tableBG, countText)
	control(114, toolbarY, 110, "Sessions: 1", c.tableBG, countText)
	control(230, toolbarY, 92, "Pivots: 0", c.tableBG, countText)
	control(328, toolbarY, 108, "Elevated: 0", c.tableBG, countText)
	control(width-552, toolbarY, 458, "(Search for Agents by Username, Hostname, Metadata, ...)", c.tableBG, c.tabIdleText)
	control(width-88, toolbarY, 80, "Actions", actionBG, actionText)
	control(8, viewTop, 116, "Targets View", c.tableBG, c.tabIdleText)
	control(126, viewTop, 124, "Session Graph", c.tableBG, c.tabIdleText)
	control(252, viewTop, 124, "Session Table", c.tabActive, c.tabText)
	static = append(static, draw.Rect{X: 252, Y: viewTop + 20, W: 124, H: 2, Fill: underline})
	return static
}

// draw returns the table and its optional check-in counter.
func (t sessionTable) draw(c palette, width float64, tl *timeline.Timeline) ([]draw.Shape, []draw.Element) {
	static := []draw.Shape{
		draw.Rect{Y: t.top, W: width, H: t.height, Fill: c.tableBG},
		draw.Rect{Y: t.top, W: width, H: csRowH, Fill: c.tableHead},
		draw.Rect{Y: t.top + csRowH, W: width, H: csRowH, Fill: c.row},
		draw.Rect{X: csPad - 8, Y: t.top + csRowH + 7, W: 12, H: 9, Radius: 1, Stroke: c.icon, StrokeWidth: 1.5},
	}
	if t.havoc && t.light {
		// Keep the selected row identifiable when the blue tint is hard to see.
		static = append(static, draw.Rect{Y: t.top + csRowH, W: 4, H: csRowH, Fill: c.icon},
			draw.Rect{X: 4, Y: t.top + csRowH, W: width - 4, H: 1, Fill: c.split})
	}
	x := csPad + 8
	var counter []draw.Element
	anchor := draw.AnchorStart
	extraWidth := 0.0
	if t.havoc {
		anchor = draw.AnchorMiddle
		extraWidth = (width - t.width) / float64(len(t.columns))
		static = append(static, draw.Rect{X: csPad - 5, Y: t.top + csRowH + 18, W: 6, H: 1, Fill: c.icon},
			draw.Rect{Y: t.top + 2*csRowH, W: width, H: 1, Fill: c.split})
	}
	for _, column := range t.columns {
		cellWidth := column.width + extraWidth
		textX := x
		if t.havoc {
			textX += cellWidth / 2
			static = append(static, draw.Rect{X: x, Y: t.top, W: 1, H: csRowH, Fill: c.split})
		}
		static = append(static, draw.Text{X: textX, Y: t.top + 16, Size: csSmall, Anchor: anchor, Runs: []draw.Run{run(column.heading, c.tableHeadText)}})
		if column.value != "" {
			static = append(static, draw.Text{X: textX, Y: t.top + csRowH + 16, Size: csSmall, Anchor: anchor, Runs: []draw.Run{run(column.value, c.rowText)}})
		}
		if column.key == "last" {
			counter = lastCheckin(tl, textX, t.top+csRowH+16, csSmall, anchor, c.rowText, lastLabel)
		}
		x += cellWidth
	}

	return static, counter
}
