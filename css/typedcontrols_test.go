package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/style"
)

// controlDeclarations are the properties of a control, a table and a grid's own
// rows, and those of a text's lines and letters, by the text of each.
func controlDeclarations() map[string]style.Declaration {
	card := style.TrackOf(style.Px(112))
	atLeast := style.MinMax(style.Px(20), style.Fr(1))
	wideCapitals := style.TextTransformUppercase
	wideCapitals.FullWidth = true
	framed := style.SliceAt(8, 12, 16, 20)
	framed.Fill = true

	return map[string]style.Declaration{
		"line-height: normal":  style.LineHeight(style.LineHeightNormal),
		"line-height: 1.4":     style.LineHeight(style.LineHeightTimes(1.4)),
		"line-height: 0":       style.LineHeight(style.LineHeightTimes(0)),
		"line-height: 40px":    style.LineHeight(style.LineHeightOf(style.Px(40))),
		"line-height: 1.5em":   style.LineHeight(style.LineHeightOf(style.Em(1.5))),
		"line-height: 120%":    style.LineHeight(style.LineHeightOf(style.Percent(120))),
		"line-height: inherit": style.LineHeight(style.Inherit),

		"letter-spacing: normal":  style.LetterSpacing(style.Auto),
		"letter-spacing: 1px":     style.LetterSpacing(style.Px(1)),
		"letter-spacing: -0.02em": style.LetterSpacing(style.Em(-0.02)),
		"letter-spacing: 5%":      style.LetterSpacing(style.Percent(5)),
		"letter-spacing: unset":   style.LetterSpacing(style.Unset),

		"text-transform: none":                 style.TextTransform(style.TextTransformNone),
		"text-transform: uppercase":            style.TextTransform(style.TextTransformUppercase),
		"text-transform: lowercase":            style.TextTransform(style.TextTransformLowercase),
		"text-transform: capitalize":           style.TextTransform(style.TextTransformCapitalize),
		"text-transform: full-width":           style.TextTransform(style.TextTransformFullWidth),
		"text-transform: full-size-kana":       style.TextTransform(style.TextTransformFullSizeKana),
		"text-transform: math-auto":            style.TextTransform(style.TextTransformMathAuto),
		"text-transform: uppercase full-width": style.TextTransform(wideCapitals),
		"text-transform: inherit":              style.TextTransform(style.Inherit),

		"appearance: none":            style.Appearance(style.AppearanceNone),
		"appearance: auto":            style.Appearance(style.AppearanceAuto),
		"appearance: button":          style.Appearance(style.AppearanceButton),
		"appearance: checkbox":        style.Appearance(style.AppearanceCheckbox),
		"appearance: listbox":         style.Appearance(style.AppearanceListbox),
		"appearance: menulist":        style.Appearance(style.AppearanceMenulist),
		"appearance: menulist-button": style.Appearance(style.AppearanceMenulistButton),
		"appearance: meter":           style.Appearance(style.AppearanceMeter),
		"appearance: progress-bar":    style.Appearance(style.AppearanceProgressBar),
		"appearance: radio":           style.Appearance(style.AppearanceRadio),
		"appearance: searchfield":     style.Appearance(style.AppearanceSearchfield),
		"appearance: slider-vertical": style.Appearance(style.AppearanceSliderVertical),
		"appearance: textarea":        style.Appearance(style.AppearanceTextarea),
		"appearance: textfield":       style.Appearance(style.AppearanceTextfield),
		"appearance: base-select":     style.Appearance(style.AppearanceBaseSelect),
		"appearance: initial":         style.Appearance(style.Initial),

		"resize: none":       style.Resize(style.ResizeNone),
		"resize: both":       style.Resize(style.ResizeBoth),
		"resize: horizontal": style.Resize(style.ResizeHorizontal),
		"resize: vertical":   style.Resize(style.ResizeVertical),
		"resize: block":      style.Resize(style.ResizeBlock),
		"resize: inline":     style.Resize(style.ResizeInline),
		"resize: inherit":    style.Resize(style.Inherit),

		"caption-side: top":     style.CaptionSide(style.CaptionTop),
		"caption-side: bottom":  style.CaptionSide(style.CaptionBottom),
		"caption-side: inherit": style.CaptionSide(style.Inherit),

		"word-spacing: normal":  style.WordSpacing(style.Auto),
		"word-spacing: 4px":     style.WordSpacing(style.Px(4)),
		"word-spacing: -0.1em":  style.WordSpacing(style.Em(-0.1)),
		"word-spacing: 50%":     style.WordSpacing(style.Percent(50)),
		"word-spacing: inherit": style.WordSpacing(style.Inherit),

		"text-indent: 0px":     style.TextIndent(style.Px(0)),
		"text-indent: 2em":     style.TextIndent(style.Em(2)),
		"text-indent: -12px":   style.TextIndent(style.Px(-12)),
		"text-indent: 10%":     style.TextIndent(style.Percent(10)),
		"text-indent: inherit": style.TextIndent(style.Inherit),

		"user-select: text":    style.UserSelect(style.UserSelectText),
		"user-select: none":    style.UserSelect(style.UserSelectNone),
		"user-select: all":     style.UserSelect(style.UserSelectAll),
		"user-select: initial": style.UserSelect(style.Initial),

		"scrollbar-width: auto":    style.ScrollbarWidth(style.ScrollbarAuto),
		"scrollbar-width: thin":    style.ScrollbarWidth(style.ScrollbarThin),
		"scrollbar-width: none":    style.ScrollbarWidth(style.ScrollbarNone),
		"scrollbar-width: inherit": style.ScrollbarWidth(style.Inherit),

		"border-image-slice: 8":               style.BorderImageSlice(style.SliceAt(8, 8, 8, 8)),
		"border-image-slice: 0":               style.BorderImageSlice(style.SliceAt(0, 0, 0, 0)),
		"border-image-slice: 8 12 16 20 fill": style.BorderImageSlice(framed),
		"border-image-slice: initial":         style.BorderImageSlice(style.Initial),

		"grid-auto-rows: 112px":                   style.GridAutoRows(card),
		"grid-auto-rows: auto":                    style.GridAutoRows(style.TrackOf(style.Auto)),
		"grid-auto-rows: 2fr":                     style.GridAutoRows(style.Fr(2)),
		"grid-auto-rows: 112px minmax(20px, 1fr)": style.GridAutoRows([]style.Track{card, atLeast}),
		"grid-auto-rows: initial":                 style.GridAutoRows(style.Initial),
	}
}

func TestAControlATableAndALineOfTextWrittenInGoSayWhatTheirTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, controlDeclarations())
}

// refusedDeclarations are values the types let a property be given that CSS has no
// text for, by what that text would be.
func refusedDeclarations() map[string]style.Declaration {
	share := style.Fr(1)
	nine := style.TrackOf(style.Px(9))
	negative := style.TrackOf(style.Px(-4))
	wideMath := style.TextTransformMathAuto
	wideMath.FullWidth = true

	return map[string]style.Declaration{
		"line-height: -1":                      style.LineHeight(style.LineHeightTimes(-1)),
		"line-height: -4px":                    style.LineHeight(style.LineHeightOf(style.Px(-4))),
		"line-height: -10%":                    style.LineHeight(style.LineHeightOf(style.Percent(-10))),
		"line-height: auto":                    style.LineHeight(style.LineHeightOf(style.Auto)),
		"line-height: max-content":             style.LineHeight(style.LineHeightOf(style.MaxContent)),
		"letter-spacing: none":                 style.LetterSpacing(style.NoLimit),
		"letter-spacing: stretch":              style.LetterSpacing(style.Stretch),
		"word-spacing: none":                   style.WordSpacing(style.NoLimit),
		"word-spacing: max-content":            style.WordSpacing(style.MaxContent),
		"text-indent: auto":                    style.TextIndent(style.Auto),
		"text-indent: none":                    style.TextIndent(style.NoLimit),
		"border-image-slice: 8 -1 8 8":         style.BorderImageSlice(style.SliceAt(8, -1, 8, 8)),
		"grid-auto-rows: ":                     style.GridAutoRows([]style.Track{}),
		"grid-auto-rows: -4px":                 style.GridAutoRows(negative),
		"grid-auto-rows: -1fr":                 style.GridAutoRows(style.Fr(-1)),
		"grid-auto-rows: stretch":              style.GridAutoRows(style.TrackOf(style.Stretch)),
		"grid-auto-rows: 9px -4px":             style.GridAutoRows([]style.Track{nine, negative}),
		"text-transform: math-auto full-width": style.TextTransform(wideMath),
		"grid-auto-rows: minmax(1fr, 9px)": style.GridAutoRows(
			style.MinMax(share.Min, nine),
		),
	}
}

func TestASheetDropsFromGoTheLinesLettersAndRowsATextDoesNotTake(t *testing.T) {
	t.Parallel()

	for text, declaration := range refusedDeclarations() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			assertKeptAsWritten(t, text, declaration)
		})
	}
}

func TestEveryAppearanceHasAName(t *testing.T) {
	t.Parallel()
	declarations := controlDeclarations()

	for _, name := range computed.AppearanceNames {
		if _, tried := declarations["appearance: "+name]; !tried {
			t.Errorf("no typed appearance is held to %q", name)
		}
	}
}

// Chrome computes them so (TestChromeComputesTheResizeOfATextareaAsBoth).
func TestAResizeIsReadAsItIsWrittenAndAutoAsBoth(t *testing.T) {
	t.Parallel()

	for declared, want := range map[string]string{
		"none":       "none",
		"auto":       "both",
		"both":       "both",
		"horizontal": "horizontal",
		"block":      "block",
		"inherit":    "none",
	} {
		sheet, warns := css.Parse("item", "p { resize: "+declared+"; }")

		require.Empty(t, warns)
		assert.Equal(t, want, computedUnder(sheet, "resize"), declared)
	}
}
