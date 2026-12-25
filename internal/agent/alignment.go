package agent

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
	"github.com/lantervale/ember/ui/style"
)

const (
	leftWord   = "left"
	noneWord   = "none"
	rightWord  = "right"
	centerWord = "center"
	middleWord = "middle"
)

// wordOf is value as an attribute that takes a word reads it.
func wordOf(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

// linesOf is the align of a block or a cell: left, right and center place the
// blocks in it too.
func linesOf(value string) []rules.Declaration {
	alignments := map[string]style.TextAlignment{
		leftWord:   computed.BlockLeft,
		rightWord:  computed.BlockRight,
		centerWord: computed.BlockCenter,
		middleWord: computed.BlockCenter,
		"justify":  style.TextAlignJustify,
	}

	alignment, known := alignments[wordOf(value)]
	if !known {
		return nil
	}

	return []rules.Declaration{style.TextAlign(alignment)}
}

// cellPlaceOf is valign, of a cell or of the row or group that hands it down.
func cellPlaceOf(value string) []rules.Declaration {
	places := map[string]style.VerticalPlace{
		"top":      style.VerticalTop,
		middleWord: style.VerticalMiddle,
		"bottom":   style.VerticalBottom,
		"baseline": style.VerticalBaseline,
	}

	place, known := places[wordOf(value)]
	if !known {
		return nil
	}

	return []rules.Declaration{style.VerticalAlign(place)}
}

// pictureAlignOf is the align of a picture or a frame: left and right float it, the
// other words stand it on its line.
func pictureAlignOf(value string) []rules.Declaration {
	places := map[string]style.VerticalPlace{
		"top":       style.VerticalTop,
		"baseline":  style.VerticalBaseline,
		"bottom":    style.VerticalBaseline,
		"texttop":   style.VerticalTextTop,
		centerWord:  values.Vertical{Align: computed.AlignBaselineMiddle},
		middleWord:  values.Vertical{Align: computed.AlignBaselineMiddle},
		"absmiddle": style.VerticalMiddle,
		"abscenter": style.VerticalMiddle,
		"absbottom": style.VerticalBottom,
	}

	word := wordOf(value)
	if side, floats := floatOf(word); floats {
		return []rules.Declaration{
			style.Float(side),
			style.VerticalAlign(style.VerticalTop),
		}
	}

	place, known := places[word]
	if !known {
		return nil
	}

	return []rules.Declaration{style.VerticalAlign(place)}
}

// tableAlignOf is the align of a table: center by its margins, a side by a float.
func tableAlignOf(value string) []rules.Declaration {
	word := wordOf(value)
	if word == centerWord {
		return centred()
	}

	side, floats := floatOf(word)
	if !floats {
		return nil
	}

	return []rules.Declaration{style.Float(side)}
}

func floatOf(word string) (style.FloatSide, bool) {
	switch word {
	case leftWord:
		return style.FloatLeft, true
	case rightWord:
		return style.FloatRight, true
	default:
		return style.FloatNone, false
	}
}

// lineAlignOf is the align of an hr, which any word but a side centres.
func lineAlignOf(value string) []rules.Declaration {
	switch wordOf(value) {
	case leftWord:
		return []rules.Declaration{
			style.MarginLeft(style.Px(0)),
			style.MarginRight(style.Auto),
		}
	case rightWord:
		return []rules.Declaration{
			style.MarginLeft(style.Auto),
			style.MarginRight(style.Px(0)),
		}
	default:
		return centred()
	}
}

func centred() []rules.Declaration {
	return []rules.Declaration{
		style.MarginLeft(style.Auto),
		style.MarginRight(style.Auto),
	}
}

// unwrapped is nowrap, whatever its value.
func unwrapped(string) []rules.Declaration {
	return style.WhiteSpace(style.WhiteSpaceNoWrap)
}

// clearedOf is the clear of a br.
func clearedOf(value string) []rules.Declaration {
	sides := map[string]style.ClearSide{
		"all":     style.ClearBoth,
		"both":    style.ClearBoth,
		leftWord:  style.ClearLeft,
		rightWord: style.ClearRight,
		noneWord:  style.ClearNone,
	}

	side, known := sides[wordOf(value)]
	if !known {
		return nil
	}

	return []rules.Declaration{style.Clear(side)}
}
