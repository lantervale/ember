package css_test

import (
	"testing"

	"github.com/lantervale/ember/ui/style"
)

// pointerDeclarations are whether the pointer finds an element, by the text of
// each.
func pointerDeclarations() map[string]style.Declaration {
	return map[string]style.Declaration{
		"pointer-events: auto":    style.PointerEvents(style.PointerEventsAuto),
		"pointer-events: none":    style.PointerEvents(style.PointerEventsNone),
		"pointer-events: inherit": style.PointerEvents(style.Inherit),
		"pointer-events: unset":   style.PointerEvents(style.Unset),
	}
}

func TestPointerEventsWrittenInGoSayWhatTheirTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, pointerDeclarations())
}
