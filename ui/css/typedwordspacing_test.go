package css_test

import (
	"testing"

	"github.com/lantervale/ember/ui/style"
)

// wordSpacingDeclarations are the room between words written in Go, by the text of
// each.
func wordSpacingDeclarations() map[string]style.Declaration {
	return map[string]style.Declaration{
		"word-spacing: normal":  style.WordSpacing(style.Auto),
		"word-spacing: 0px":     style.WordSpacing(style.Px(0)),
		"word-spacing: 4px":     style.WordSpacing(style.Px(4)),
		"word-spacing: -0.1em":  style.WordSpacing(style.Em(-0.1)),
		"word-spacing: 0.5rem":  style.WordSpacing(style.Rem(0.5)),
		"word-spacing: 50%":     style.WordSpacing(style.Percent(50)),
		"word-spacing: -20%":    style.WordSpacing(style.Percent(-20)),
		"word-spacing: inherit": style.WordSpacing(style.Inherit),
		"word-spacing: initial": style.WordSpacing(style.Initial),
	}
}

func TestTheRoomBetweenWordsWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, wordSpacingDeclarations())
}

// refusedWordSpacings are the sizes the types let WordSpacing be given that CSS has
// no text for, by what that text would be.
func refusedWordSpacings() map[string]style.Declaration {
	return map[string]style.Declaration{
		"word-spacing: none":        style.WordSpacing(style.NoLimit),
		"word-spacing: stretch":     style.WordSpacing(style.Stretch),
		"word-spacing: min-content": style.WordSpacing(style.MinContent),
		"word-spacing: max-content": style.WordSpacing(style.MaxContent),
		"word-spacing: fit-content": style.WordSpacing(style.FitContent),
	}
}

func TestASheetDropsFromGoTheRoomBetweenWordsATextDoesNotTake(t *testing.T) {
	t.Parallel()

	for text, declaration := range refusedWordSpacings() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			assertKeptAsWritten(t, text, declaration)
		})
	}
}
