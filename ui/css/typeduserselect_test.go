package css_test

import (
	"testing"

	"github.com/lantervale/ember/ui/style"
)

// userSelectDeclarations are the ways a selection takes a text written in Go, by
// the text of each. auto has none of its own: set on an element it is text, and
// Initial gives it.
func userSelectDeclarations() map[string]style.Declaration {
	return map[string]style.Declaration{
		"user-select: text":    style.UserSelect(style.UserSelectText),
		"user-select: none":    style.UserSelect(style.UserSelectNone),
		"user-select: all":     style.UserSelect(style.UserSelectAll),
		"user-select: initial": style.UserSelect(style.Initial),
		"user-select: inherit": style.UserSelect(style.Inherit),
	}
}

func TestASelectionWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, userSelectDeclarations())
}

// refusedUserSelects are the kinds the types let UserSelect be given that CSS has no
// text for, by what that text would be.
func refusedUserSelects() map[string]style.Declaration {
	return map[string]style.Declaration{
		"user-select: 3":   style.UserSelect(style.UserSelectAll + 1),
		"user-select: 255": style.UserSelect(style.UserSelectKind(255)),
	}
}

func TestASheetDropsFromGoASelectionATextDoesNotTake(t *testing.T) {
	t.Parallel()

	for text, declaration := range refusedUserSelects() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			assertKeptAsWritten(t, text, declaration)
		})
	}
}
