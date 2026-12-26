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

// textIndentDeclarations are the indents of a first line written in Go, by the text
// of each.
func textIndentDeclarations() map[string]style.Declaration {
	return map[string]style.Declaration{
		"text-indent: 0px":   style.TextIndent(style.Px(0)),
		"text-indent: 2em":   style.TextIndent(style.Em(2)),
		"text-indent: -12px": style.TextIndent(style.Px(-12)),
		"text-indent: 10%":   style.TextIndent(style.Percent(10)),
		"text-indent: 2em hanging": style.TextIndent(style.TextIndentKind{
			Length:  style.Em(2),
			Hanging: true,
		}),
		"text-indent: 1rem each-line": style.TextIndent(style.TextIndentKind{
			Length:   style.Rem(1),
			EachLine: true,
		}),
		"text-indent: 5% hanging each-line": style.TextIndent(style.TextIndentKind{
			Length:   style.Percent(5),
			Hanging:  true,
			EachLine: true,
		}),
		"text-indent: inherit": style.TextIndent(style.Inherit),
	}
}

func TestTheIndentOfAFirstLineWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, textIndentDeclarations())
}

// refusedTextIndents are the sizes the types let TextIndent be given that CSS has no
// text for, by what that text would be.
func refusedTextIndents() map[string]style.Declaration {
	return map[string]style.Declaration{
		"text-indent: auto":        style.TextIndent(style.Auto),
		"text-indent: none":        style.TextIndent(style.NoLimit),
		"text-indent: min-content": style.TextIndent(style.MinContent),
		"text-indent: stretch":     style.TextIndent(style.Stretch),
		"text-indent: fit-content hanging": style.TextIndent(style.TextIndentKind{
			Length:  style.FitContent,
			Hanging: true,
		}),
	}
}

func TestASheetDropsFromGoTheIndentOfAFirstLineATextDoesNotTake(t *testing.T) {
	t.Parallel()

	for text, declaration := range refusedTextIndents() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			assertKeptAsWritten(t, text, declaration)
		})
	}
}

// A late size is the indent of the first line alone, settled on the element, as a
// late indent is: a variable that holds a size gives it.
func TestALateIndentWrittenInGoIsSettledOnTheElement(t *testing.T) {
	t.Parallel()
	hanging := style.TextIndentKind{Length: style.Em(2), Hanging: true}

	for text, late := range map[string]style.Declaration{
		"text-indent: 2em":         style.TextIndent(settledTo(style.Em(2))),
		"text-indent: 2em hanging": style.TextIndent(settledTo(hanging)),
	} {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			inGo, warns := cascade.SheetOf("item", style.Rule(selector.Tag("p"), late))
			require.Empty(t, warns)
			inText, warns := css.Parse("item", "p { "+text+"; }")
			require.Empty(t, warns)

			assert.True(t, late.MayInherit())
			assert.Equal(t, computedUnder(inText, "text-indent"), computedUnder(inGo, "text-indent"))
		})
	}
}
