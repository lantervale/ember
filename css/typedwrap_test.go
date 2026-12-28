package css_test

import (
	"testing"

	"github.com/lantervale/ember/ui/style"
)

// wrapDeclarations are how a flex container wraps its items and where its lines
// stand, by the text of each.
func wrapDeclarations() map[string]style.Declaration {
	return map[string]style.Declaration{
		"flex-wrap: nowrap":               style.FlexWrap(style.FlexNoWrap),
		"flex-wrap: wrap":                 style.FlexWrap(style.FlexWraps),
		"flex-wrap: wrap-reverse":         style.FlexWrap(style.FlexWrapsReverse),
		"flex-wrap: balance":              style.FlexWrap(style.FlexBalance),
		"flex-wrap: wrap-reverse balance": style.FlexWrap(style.FlexBalanceReverse),
		"flex-wrap: inherit":              style.FlexWrap(style.Inherit),

		"align-content: normal":        style.AlignContent(style.AlignNormal),
		"align-content: start":         style.AlignContent(style.AlignStart),
		"align-content: end":           style.AlignContent(style.AlignEnd),
		"align-content: flex-start":    style.AlignContent(style.AlignFlexStart),
		"align-content: flex-end":      style.AlignContent(style.AlignFlexEnd),
		"align-content: center":        style.AlignContent(style.AlignCenter),
		"align-content: baseline":      style.AlignContent(style.AlignBaseline),
		"align-content: stretch":       style.AlignContent(style.AlignStretch),
		"align-content: space-between": style.AlignContent(style.AlignSpaceBetween),
		"align-content: space-around":  style.AlignContent(style.AlignSpaceAround),
		"align-content: space-evenly":  style.AlignContent(style.AlignSpaceEvenly),
		"align-content: initial":       style.AlignContent(style.Initial),
	}
}

func TestAWrapAndItsLinesWrittenInGoSayWhatTheirTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, wrapDeclarations())
}

// refusedWraps are alignments the types let align-content be given that CSS has no
// text for, by what that text would be.
func refusedWraps() map[string]style.Declaration {
	return map[string]style.Declaration{
		"align-content: auto": style.AlignContent(style.AlignAuto),
	}
}

func TestASheetDropsFromGoTheAlignmentsOfLinesATextDoesNotTake(t *testing.T) {
	t.Parallel()

	for text, declaration := range refusedWraps() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			assertKeptAsWritten(t, text, declaration)
		})
	}
}
