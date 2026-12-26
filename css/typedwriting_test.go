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

// decorationDeclarations are how the lines of a text are drawn, by the text of each.
func decorationDeclarations() map[string]style.Declaration {
	return map[string]style.Declaration{
		"text-decoration-color: rgb(241, 90, 43)": style.TextDecorationColor(style.RGB(241, 90, 43)),
		"text-decoration-color: currentcolor":     style.TextDecorationColor(style.CurrentColor),
		"text-decoration-color: inherit":          style.TextDecorationColor(style.Inherit),

		"text-decoration-style: solid":   style.TextDecorationStyle(style.TextDecorationSolid),
		"text-decoration-style: double":  style.TextDecorationStyle(style.TextDecorationDouble),
		"text-decoration-style: dotted":  style.TextDecorationStyle(style.TextDecorationDotted),
		"text-decoration-style: dashed":  style.TextDecorationStyle(style.TextDecorationDashed),
		"text-decoration-style: initial": style.TextDecorationStyle(style.Initial),

		"text-decoration-thickness: 9px":       style.TextDecorationThickness(style.Px(9)),
		"text-decoration-thickness: 0.1em":     style.TextDecorationThickness(style.Em(0.1)),
		"text-decoration-thickness: 10%":       style.TextDecorationThickness(style.Percent(10)),
		"text-decoration-thickness: -1px":      style.TextDecorationThickness(style.Px(-1)),
		"text-decoration-thickness: auto":      style.TextDecorationThickness(style.Auto),
		"text-decoration-thickness: from-font": style.TextDecorationThickness(style.TextDecorationFromFont),
		"text-decoration-thickness: unset":     style.TextDecorationThickness(style.Unset),

		"text-underline-offset: 4px":     style.TextUnderlineOffset(style.Px(4)),
		"text-underline-offset: -2px":    style.TextUnderlineOffset(style.Px(-2)),
		"text-underline-offset: 25%":     style.TextUnderlineOffset(style.Percent(25)),
		"text-underline-offset: auto":    style.TextUnderlineOffset(style.Auto),
		"text-underline-offset: inherit": style.TextUnderlineOffset(style.Inherit),
	}
}

// writingDeclarations are how a text is read and broken, by the text of each.
func writingDeclarations() map[string]style.Declaration {
	return map[string]style.Declaration{
		"word-break: normal":    style.WordBreak(style.WordBreakNormal),
		"word-break: break-all": style.WordBreak(style.WordBreakAll),
		"word-break: keep-all":  style.WordBreak(style.WordBreakKeepAll),
		"word-break: inherit":   style.WordBreak(style.Inherit),

		"font-kerning: auto":    style.FontKerning(style.FontKerningAuto),
		"font-kerning: normal":  style.FontKerning(style.FontKerningNormal),
		"font-kerning: none":    style.FontKerning(style.FontKerningNone),
		"font-kerning: inherit": style.FontKerning(style.Inherit),

		"direction: ltr":     style.Direction(style.DirectionLTR),
		"direction: rtl":     style.Direction(style.DirectionRTL),
		"direction: initial": style.Direction(style.Initial),

		"unicode-bidi: normal":           style.UnicodeBidi(style.UnicodeBidiNormal),
		"unicode-bidi: embed":            style.UnicodeBidi(style.UnicodeBidiEmbed),
		"unicode-bidi: isolate":          style.UnicodeBidi(style.UnicodeBidiIsolate),
		"unicode-bidi: bidi-override":    style.UnicodeBidi(style.UnicodeBidiOverride),
		"unicode-bidi: isolate-override": style.UnicodeBidi(style.UnicodeBidiIsolateOverride),
		"unicode-bidi: plaintext":        style.UnicodeBidi(style.UnicodeBidiPlaintext),
		"unicode-bidi: unset":            style.UnicodeBidi(style.Unset),

		"list-style-position: outside": style.ListStylePosition(style.ListOutside),
		"list-style-position: inside":  style.ListStylePosition(style.ListInside),
		"list-style-position: inherit": style.ListStylePosition(style.Inherit),
	}
}

// placeDeclarations are the places of an item, and what an element is to its window,
// by the text of each.
func placeDeclarations() map[string]style.Declaration {
	return map[string]style.Declaration{
		"order: 3":       style.Order(3),
		"order: -1":      style.Order(-1),
		"order: initial": style.Order(style.Initial),

		"grid-row-start: 2":      style.GridRowStart(style.Line(2)),
		"grid-row-start: span 2": style.GridRowStart(style.Span(2)),
		"grid-row-end: -1":       style.GridRowEnd(style.Line(-1)),
		"grid-row-end: inherit":  style.GridRowEnd(style.Inherit),

		"app-region: drag":    style.AppRegion(style.AppRegionDrag),
		"app-region: no-drag": style.AppRegion(style.AppRegionNoDrag),
		"app-region: inherit": style.AppRegion(style.Inherit),

		"scrollbar-color: rgb(255, 0, 0) rgb(0, 0, 255)": style.ScrollbarColor(
			style.RGB(255, 0, 0),
			style.RGB(0, 0, 255),
		),
		"scrollbar-color: currentcolor transparent": style.ScrollbarColor(style.CurrentColor, style.Transparent),
	}
}

func TestHowATextIsWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, decorationDeclarations())
	saysAsWritten(t, writingDeclarations())
	saysAsWritten(t, placeDeclarations())
}

// GridRow is its two lines, as the shorthand is.
func TestAGridRowWrittenInGoIsItsTwoLines(t *testing.T) {
	t.Parallel()
	inText, warns := css.Parse("item", "p { grid-row: 2 / span 3 }")
	require.Empty(t, warns)

	row := style.GridRow(style.Line(2), style.Span(3))
	inGo, refused := cascade.SheetOf("item", style.Rule(selector.Tag("p"), row))

	require.Empty(t, refused)
	for _, name := range []string{"grid-row-start", "grid-row-end"} {
		assert.Equal(t, computedUnder(inText, name), computedUnder(inGo, name), name)
	}
}

// refusedWriting are values the types let these properties be given that CSS has no
// text for, by a text CSS refuses in their place.
func refusedWriting() map[string]style.Declaration {
	return map[string]style.Declaration{
		"text-decoration-thickness: max-content": style.TextDecorationThickness(style.MaxContent),
		"text-underline-offset: max-content":     style.TextUnderlineOffset(style.MaxContent),
		"grid-row-start: 0":                      style.GridRowStart(style.Line(0)),
		"text-decoration-style: 4":               style.TextDecorationStyle(style.TextDecorationStyleKind(4)),
		"word-break: 4":                          style.WordBreak(style.WordBreakKind(4)),
		"font-kerning: 3":                        style.FontKerning(style.FontKerningKind(3)),
		"direction: 2":                           style.Direction(style.DirectionKind(2)),
		"unicode-bidi: 6":                        style.UnicodeBidi(style.UnicodeBidiKind(6)),
		"app-region: 0":                          style.AppRegion(style.AppRegionKind(0)),
		"app-region: 3":                          style.AppRegion(style.AppRegionKind(3)),
	}
}

func TestASheetDropsFromGoTheWritingATextDoesNotTake(t *testing.T) {
	t.Parallel()

	for text, declaration := range refusedWriting() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			assertKeptAsWritten(t, text, declaration)
		})
	}
}
