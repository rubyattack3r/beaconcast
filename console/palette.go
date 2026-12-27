package console

import (
	"github.com/rubyattack3r/beaconcast/draw"
	"github.com/rubyattack3r/beaconcast/scene"
)

// A palette defines the colors for a theme and mode.
type palette struct {
	window, title, tableBG, tableHead, tableHeadText, row, rowText, split,
	tabsBG, tabActive, tabText, tabIdle, tabIdleText, console, text, info, good,
	bad, echo, statusBG, statusText, statusAccent, input, inputText, prompt,
	cursor, icon, page, timestamp draw.Color
}

var csDark = palette{
	window: "#1c1c1c", title: "#8a8a8a", tableBG: "#141414", tableHead: "#262626",
	tableHeadText: "#b0b0b0", row: "#1f3f66", rowText: "#ffffff", split: "#2e2e2e",
	tabsBG: "#232323", tabActive: "#000000", tabText: "#e0e0e0", tabIdle: "#34393f", tabIdleText: "#b0b0b0",
	console: "#000000", text: "#d0d0d0", info: "#5fafff", good: "#5fd75f", bad: "#ff5f5f",
	statusBG: "#2b2b2b", statusText: "#d0d0d0", statusAccent: "#5fafff",
	echo: "#ffffff", input: "#000000", inputText: "#d0d0d0", prompt: "#ffffff",
	cursor: "#d0d0d0", icon: "#9fd3ff", page: "#0d1117",
}

var csLight = palette{
	window: "#e6e6e6", title: "#555555", tableBG: "#ffffff", tableHead: "#dcdcdc",
	tableHeadText: "#333333", row: "#b8cfe5", rowText: "#000000", split: "#cccccc",
	// The console stays dark in both modes, as in the client's light theme.
	tabsBG: "#d9d9d9", tabActive: "#ffffff", tabText: "#111111", tabIdle: "#c9d6e6", tabIdleText: "#333333",
	console: csDark.console, text: csDark.text, info: csDark.info, good: csDark.good, bad: csDark.bad,
	statusBG: "#e2e2e2", statusText: "#1c1c1c", statusAccent: "#1f5fa0",
	echo: csDark.echo, input: "#ffffff", inputText: "#000000", prompt: "#000000", cursor: "#1c1c1c", icon: "#3a6ea5", page: "#ffffff",
}

var havocDark = palette{
	window: "#2c2f36", title: "#c1c4d2", tableBG: "#24252b", tableHead: "#37383e", tableHeadText: "#c6cad8",
	row: "#24252b", rowText: "#faf8ff", split: "#414454",
	tabsBG: "#2c2f36", tabActive: "#393e50", tabText: "#f4f5ff", tabIdle: "#383c4c", tabIdleText: "#b0b2c1",
	console: "#24252b", text: "#ececf1", info: "#61cce6", good: "#51d8ba", bad: "#ff7089", echo: "#61cce6",
	statusBG: "#282b33", statusText: "#ececf1", statusAccent: "#ececf1",
	input: "#1f2127", inputText: "#f5f6fc", prompt: "#a1a5b1", cursor: "#61cce6", icon: "#7ebaff", page: "#414454", timestamp: "#9298ac",
}

var havocLight = palette{
	window: "#edf1f6", title: "#344357", tableBG: "#ffffff", tableHead: "#e2e8f0", tableHeadText: "#3c4c60",
	row: "#cde5ff", rowText: "#142c48", split: "#b9c6d6",
	tabsBG: "#e2e8f0", tabActive: "#e3f0ff", tabText: "#164a74", tabIdle: "#ffffff", tabIdleText: "#516074",
	timestamp: havocDark.timestamp, console: havocDark.console, text: havocDark.text, info: havocDark.info, good: havocDark.good, bad: havocDark.bad, echo: havocDark.echo,
	statusBG: "#e2e8f0", statusText: "#1e3046", statusAccent: "#1e3046",
	input: "#ffffff", inputText: "#142c48", prompt: "#516074", cursor: "#1663ac", icon: "#1663ac", page: "#ffffff",
}

func paletteFor(sc *scene.Scene) palette {
	if sc.Theme == scene.ThemeHavocPro {
		if sc.Mode == scene.ModeLight {
			return havocLight
		}
		return havocDark
	}
	if sc.Mode == scene.ModeLight {
		return csLight
	}
	return csDark
}
