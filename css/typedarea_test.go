package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// areaWords are the words of position-area with a name in Go, by their text.
func areaWords() map[string]style.AreaWord {
	return map[string]style.AreaWord{
		"center":                 style.AreaCenter,
		"span-all":               style.AreaSpanAll,
		"left":                   style.AreaLeft,
		"span-left":              style.AreaSpanLeft,
		"right":                  style.AreaRight,
		"span-right":             style.AreaSpanRight,
		"top":                    style.AreaTop,
		"span-top":               style.AreaSpanTop,
		"bottom":                 style.AreaBottom,
		"span-bottom":            style.AreaSpanBottom,
		"start":                  style.AreaStart,
		"span-start":             style.AreaSpanStart,
		"end":                    style.AreaEnd,
		"span-end":               style.AreaSpanEnd,
		"x-start":                style.AreaXStart,
		"span-x-start":           style.AreaSpanXStart,
		"x-end":                  style.AreaXEnd,
		"span-x-end":             style.AreaSpanXEnd,
		"y-start":                style.AreaYStart,
		"span-y-start":           style.AreaSpanYStart,
		"y-end":                  style.AreaYEnd,
		"span-y-end":             style.AreaSpanYEnd,
		"inline-start":           style.AreaInlineStart,
		"span-inline-start":      style.AreaSpanInlineStart,
		"inline-end":             style.AreaInlineEnd,
		"span-inline-end":        style.AreaSpanInlineEnd,
		"block-start":            style.AreaBlockStart,
		"span-block-start":       style.AreaSpanBlockStart,
		"block-end":              style.AreaBlockEnd,
		"span-block-end":         style.AreaSpanBlockEnd,
		"self-start":             style.AreaSelfStart,
		"span-self-start":        style.AreaSpanSelfStart,
		"self-end":               style.AreaSelfEnd,
		"span-self-end":          style.AreaSpanSelfEnd,
		"self-x-start":           style.AreaSelfXStart,
		"span-self-x-start":      style.AreaSpanSelfXStart,
		"self-x-end":             style.AreaSelfXEnd,
		"span-self-x-end":        style.AreaSpanSelfXEnd,
		"self-y-start":           style.AreaSelfYStart,
		"span-self-y-start":      style.AreaSpanSelfYStart,
		"self-y-end":             style.AreaSelfYEnd,
		"span-self-y-end":        style.AreaSpanSelfYEnd,
		"self-inline-start":      style.AreaSelfInlineStart,
		"span-self-inline-start": style.AreaSpanSelfInlineStart,
		"self-inline-end":        style.AreaSelfInlineEnd,
		"span-self-inline-end":   style.AreaSpanSelfInlineEnd,
		"self-block-start":       style.AreaSelfBlockStart,
		"span-self-block-start":  style.AreaSpanSelfBlockStart,
		"self-block-end":         style.AreaSelfBlockEnd,
		"span-self-block-end":    style.AreaSpanSelfBlockEnd,
	}
}

// Every pair of words is taken or refused as its text is, and says the same.
func TestAPositionAreaWrittenInGoIsTheOneOfItsText(t *testing.T) {
	t.Parallel()

	for first, a := range areaWords() {
		for second, b := range areaWords() {
			text := "position-area: " + first + " " + second
			written, _ := css.ParseInline(text)

			sheet, warns := cascade.SheetOf("item", style.Rule(selector.Tag("p"), style.PositionArea(a, b)))

			kept := sheet.Rules[0].Declarations()
			require.Len(t, kept, len(written), text)
			require.Len(t, warns, 1-len(kept), text)
			if len(kept) == 0 {
				continue
			}

			specified, _ := kept[0].Specified()
			fromText, _ := written[0].Specified()
			assert.Equal(t, fromText, specified, text)
		}
	}
}

// areaDeclarations are places beside an anchor, by the text of each.
func areaDeclarations() map[string]style.Declaration {
	return map[string]style.Declaration{
		"position-area: span-right bottom":      style.PositionArea(style.AreaSpanRight, style.AreaBottom),
		"position-area: bottom span-right":      style.PositionArea(style.AreaBottom, style.AreaSpanRight),
		"position-area: bottom span-all":        style.PositionArea(style.AreaBottom, style.AreaSpanAll),
		"position-area: center center":          style.PositionArea(style.AreaCenter, style.AreaCenter),
		"position-area: left center":            style.PositionArea(style.AreaLeft, style.AreaCenter),
		"position-area: start span-end":         style.PositionArea(style.AreaStart, style.AreaSpanEnd),
		"position-area: x-start span-y-end":     style.PositionArea(style.AreaXStart, style.AreaSpanYEnd),
		"position-area: block-end inline-start": style.PositionArea(style.AreaBlockEnd, style.AreaInlineStart),
		"position-area: span-self-block-end self-inline-start": style.PositionArea(
			style.AreaSpanSelfBlockEnd,
			style.AreaSelfInlineStart,
		),
	}
}

func TestAPositionAreaWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, areaDeclarations())
}
