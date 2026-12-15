package main

import (
	"github.com/egoist/mygo/ui"
	"github.com/volcanicll/diffscope/internal/highlight"
)

// palette is the colors of the review, in the light or the dark.
type palette struct {
	appBg      ui.Color // behind the cards
	code       ui.Color // the code's own color
	lineNumber ui.Color
	codeBg     ui.Color // the background of the cards
	addBg      ui.Color
	addGutter  ui.Color
	addWord    ui.Color
	addBar     ui.Color
	addText    ui.Color // +N counts
	delBg      ui.Color
	delGutter  ui.Color
	delWord    ui.Color
	delBar     ui.Color
	delText    ui.Color
	emptySide  ui.Color // the side of a split row without a line
	gapBg      ui.Color // "N unmodified lines"
	gapText    ui.Color
	cardBorder ui.Color
	headerBg   ui.Color
	pill       ui.Color // the background of counts and badges
	hover      ui.Color // what is under the pointer
	selection  ui.Color // selected line wash
	activeLine ui.Color // active line rule and numbers
	focus      ui.Color // keyboard focus ring
	danger     ui.Color // conflict and destructive status
	match      ui.Color // a match of the find bar
	matchNow   ui.Color // the current match
	viewed     ui.Color
	ref        ui.Color // commit hashes and generated files
	modified   ui.Color // a modified file's status
	merged     ui.Color // a merged pull request
	muted      ui.Color
	syntax     [highlight.NumClasses]ui.Color
	term       termPalette // the terminal panel's colors
}

// termPalette is the colors of the terminal: the 16 ANSI colors, and the
// ones the emulator's defaults and cursor paint with.
type termPalette struct {
	fg, bg     ui.Color
	cursor     ui.Color
	cursorText ui.Color
	selection  ui.Color
	ansi       [16]ui.Color
}

var (
	lightPalette = palette{
		appBg:      ui.Hex("#f8f8f6"),
		code:       ui.Hex("#111111"),
		lineNumber: ui.Hex("#9a9a9a"),
		codeBg:     ui.Hex("#ffffff"),
		addBg:      ui.Hex("#e2f7ea"),
		addGutter:  ui.Hex("#d3f3df"),
		addWord:    ui.RGBA(13, 190, 78, 0.20),
		addBar:     ui.Hex("#0dbe4e"),
		addText:    ui.RGB(31, 122, 68),
		delBg:      ui.Hex("#ffe6e8"),
		delGutter:  ui.Hex("#ffd9dc"),
		delWord:    ui.RGBA(255, 46, 63, 0.17),
		delBar:     ui.Hex("#ff2e3f"),
		delText:    ui.RGB(184, 49, 47),
		emptySide:  ui.Hex("#fafafa"),
		gapBg:      ui.Hex("#f4f4f4"),
		gapText:    ui.Hex("#8a8a8a"),
		cardBorder: ui.RGBA(17, 17, 17, 0.10),
		headerBg:   ui.Hex("#ffffff"),
		pill:       ui.RGBA(127, 127, 127, 0.11),
		hover:      ui.RGBA(127, 127, 127, 0.11),
		selection:  ui.RGBA(61, 135, 245, 0.13),
		activeLine: ui.Hex("#3d87f5"),
		focus:      ui.Hex("#3d87f5"),
		danger:     ui.Hex("#c4232e"),

		match:    ui.RGBA(255, 216, 92, 0.65),
		matchNow: ui.RGBA(255, 176, 46, 0.96),
		viewed:   ui.RGB(31, 122, 68),
		ref:      ui.Hex("#c56e0e"),
		modified: ui.Hex("#a8690a"),
		merged:   ui.Hex("#8250df"),
		muted:    ui.RGBA(17, 17, 17, 0.48),
		term: termPalette{
			fg:         ui.Hex("#333333"),
			bg:         ui.Hex("#f9f9f7"),
			cursor:     ui.Hex("#333333"),
			cursorText: ui.Hex("#f9f9f7"),
			selection:  ui.RGBA(61, 135, 245, 0.28),
			ansi: [16]ui.Color{
				ui.Hex("#3e3e3e"), ui.Hex("#c91b00"), ui.Hex("#1a7f37"), ui.Hex("#b25e09"),
				ui.Hex("#2456a4"), ui.Hex("#bb28c7"), ui.Hex("#0072a8"), ui.Hex("#767676"),
				ui.Hex("#6f6f6f"), ui.Hex("#f93232"), ui.Hex("#1a9f3c"), ui.Hex("#d97b00"),
				ui.Hex("#3b7de8"), ui.Hex("#d338d3"), ui.Hex("#1f9fc0"), ui.Hex("#333333"),
			},
		},
	}
	darkPalette = palette{
		appBg:      ui.Hex("#141414"),
		code:       ui.Hex("#c8c8c8"),
		lineNumber: ui.Hex("#6c6c6c"),
		codeBg:     ui.Hex("#1c1c1c"),
		addBg:      ui.Hex("#22382a"),
		addGutter:  ui.Hex("#2a4632"),
		addWord:    ui.RGBA(94, 204, 113, 0.22),
		addBar:     ui.Hex("#5ecc71"),
		addText:    ui.RGB(111, 208, 148),
		delBg:      ui.Hex("#40262a"),
		delGutter:  ui.Hex("#52302f"),
		delWord:    ui.RGBA(255, 103, 98, 0.24),
		delBar:     ui.Hex("#ff6762"),
		delText:    ui.RGB(238, 126, 126),
		emptySide:  ui.Hex("#202020"),
		gapBg:      ui.Hex("#262626"),
		gapText:    ui.Hex("#8a8a8a"),
		cardBorder: ui.RGBA(230, 230, 230, 0.10),
		headerBg:   ui.Hex("#232323"),
		pill:       ui.RGBA(127, 127, 127, 0.16),
		hover:      ui.RGBA(127, 127, 127, 0.16),
		selection:  ui.RGBA(90, 150, 255, 0.18),
		activeLine: ui.Hex("#5a96ff"),
		focus:      ui.Hex("#5a96ff"),
		danger:     ui.Hex("#ff7b72"),

		match:    ui.RGBA(255, 216, 92, 0.38),
		matchNow: ui.RGBA(255, 176, 46, 0.80),
		viewed:   ui.RGB(111, 208, 148),
		ref:      ui.Hex("#eb9a3d"),
		modified: ui.Hex("#d4a72c"),
		merged:   ui.Hex("#a371f7"),
		muted:    ui.RGBA(230, 230, 230, 0.48),
		term: termPalette{
			fg:         ui.Hex("#d6d6d6"),
			bg:         ui.Hex("#101010"),
			cursor:     ui.Hex("#d6d6d6"),
			cursorText: ui.Hex("#101010"),
			selection:  ui.RGBA(90, 150, 255, 0.35),
			ansi: [16]ui.Color{
				ui.Hex("#2f2f2f"), ui.Hex("#cc4a45"), ui.Hex("#57a24e"), ui.Hex("#c7a541"),
				ui.Hex("#5a8fd6"), ui.Hex("#b350c8"), ui.Hex("#4fb0c8"), ui.Hex("#c8c8c8"),
				ui.Hex("#6b6b6b"), ui.Hex("#ff6f6b"), ui.Hex("#6fd599"), ui.Hex("#e8c66a"),
				ui.Hex("#7ba7e8"), ui.Hex("#d98ae8"), ui.Hex("#6fd0e0"), ui.Hex("#f0f0f0"),
			},
		},
	}
)

func init() {
	// Licht and Dunkel, the light and the dark palettes.
	light := map[highlight.Class]string{
		highlight.Comment: "#919191", highlight.Preproc: "#adadad", highlight.Keyword: "#352de3",
		highlight.Type: "#c56e0e", highlight.LangConst: "#626fc9", highlight.Function: "#284181",
		highlight.ClassName: "#bb28c7", highlight.Exception: "#f93232", highlight.Number: "#dd3c2f",
		highlight.String: "#00a33f", highlight.Escape: "#00a33f", highlight.Regexp: "#699d36",
		highlight.Tag: "#0072c8", highlight.Attribute: "#0072c8", highlight.Property: "#444444",
		highlight.Heading: "#111111", highlight.Inserted: "#1a7f37", highlight.Deleted: "#c4232e",
	}
	dark := map[highlight.Class]string{
		highlight.Comment: "#919191", highlight.Preproc: "#adadad", highlight.Keyword: "#6a93cf",
		highlight.Type: "#eb9a3d", highlight.LangConst: "#7b8cfd", highlight.Function: "#7b8cfd",
		highlight.ClassName: "#f06efb", highlight.Exception: "#f93232", highlight.Number: "#db584d",
		highlight.String: "#52ce81", highlight.Escape: "#52ce81", highlight.Regexp: "#699d36",
		highlight.Tag: "#6a93cf", highlight.Attribute: "#6a93cf", highlight.Property: "#c8c8c8",
		highlight.Heading: "#e8e8e8", highlight.Inserted: "#56d364", highlight.Deleted: "#ff7b72",
	}
	lightPalette.syntax[highlight.Plain] = lightPalette.code
	darkPalette.syntax[highlight.Plain] = darkPalette.code
	for k, v := range light {
		lightPalette.syntax[k] = ui.Hex(v)
	}
	for k, v := range dark {
		darkPalette.syntax[k] = ui.Hex(v)
	}
}

func paletteFor(t *ui.Theme) *palette {
	if t.Dark {
		return &darkPalette
	}
	return &lightPalette
}
