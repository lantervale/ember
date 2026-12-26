package css_test

import (
	"testing"

	"github.com/lantervale/ember/ui/style"
)

// textLineDeclarations are the lines drawn with a text and the edges of its
// glyphs, by the text of each.
func textLineDeclarations() map[string]style.Declaration {
	under := style.TextDecorationUnderline
	over := style.TextDecorationOverline
	through := style.TextDecorationLineThrough

	return map[string]style.Declaration{
		"text-decoration-line: none":                            style.TextDecorationLine(style.TextDecorationNone),
		"text-decoration-line: underline":                       style.TextDecorationLine(under),
		"text-decoration-line: overline":                        style.TextDecorationLine(over),
		"text-decoration-line: line-through":                    style.TextDecorationLine(through),
		"text-decoration-line: underline line-through":          style.TextDecorationLine(under | through),
		"text-decoration-line: underline overline line-through": style.TextDecorationLine(under | over | through),
		"text-decoration-line: inherit":                         style.TextDecorationLine(style.Inherit),

		"-webkit-font-smoothing: auto":                 style.FontSmoothing(style.FontSmoothingAuto),
		"-webkit-font-smoothing: none":                 style.FontSmoothing(style.FontSmoothingNone),
		"-webkit-font-smoothing: antialiased":          style.FontSmoothing(style.FontSmoothingAntialiased),
		"-webkit-font-smoothing: subpixel-antialiased": style.FontSmoothing(style.FontSmoothingSubpixel),
		"-webkit-font-smoothing: initial":              style.FontSmoothing(style.Initial),
	}
}

func TestATextsLinesAndEdgesWrittenInGoSayWhatTheirTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, textLineDeclarations())
}

// refusedTextLines are values the types let these properties be given that CSS has
// no text for, by a text CSS refuses in their place.
func refusedTextLines() map[string]style.Declaration {
	both := style.FontSmoothingNone
	both.Exact = true

	return map[string]style.Declaration{
		"text-decoration-line: 8":                  style.TextDecorationLine(style.TextDecorationLineKind(8)),
		"-webkit-font-smoothing: none antialiased": style.FontSmoothing(both),
	}
}

func TestASheetDropsFromGoTheLinesAndEdgesATextDoesNotTake(t *testing.T) {
	t.Parallel()

	for text, declaration := range refusedTextLines() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			assertKeptAsWritten(t, text, declaration)
		})
	}
}
