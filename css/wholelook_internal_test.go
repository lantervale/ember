package css

import (
	"fmt"
	"slices"
	"sync"

	"github.com/lantervale/ember/internal/agent"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// gameLook is the look of a game's screen, shared by the tests that compute without
// Transitions.
//
//nolint:gochecknoglobals // built once
var gameLook = sync.OnceValue(func() []*Sheet {
	return []*Sheet{wholeLook(false, false)}
})

// Compute is the cascade's, with elements that look as in a game's screen.
func Compute(root *dom.Node, sheets []*Sheet) []rules.Warning {
	return cascade.Compute(root, gameLook(), sheets)
}

// NewTransitions are the cascade's, given the sets a program usually gives.
// Inspected is inspect for the tests of css_test, which build a tree without a
// Document.
func Inspected(e cascade.StyledElement) Inspector { return inspect(e) }

func NewTransitions() *cascade.Transitions {
	tr := cascade.NewTransitions()
	for _, set := range []rules.Stylesheet{agent.Defaults(), agent.Base(), agent.Controls()} {
		tr.AddDefault(set)
	}

	return tr
}

// wholeLook is the look of ui's own boxes and of the three sets a program gives, as one
// sheet: that of a page read as a browser's or of a game's screen, with the family of
// the page unless it has its own.
func wholeLook(browser, ownFamily bool) *Sheet {
	var runs []rules.Run
	if !ownFamily {
		runs = append(runs, agent.RootFamily()...)
	}
	runs = slices.Concat(runs, agent.Default())
	if browser {
		runs = append(runs, agent.BrowserDefault()...)
	}

	sheet, warnings := cascade.SheetOfRuns("user-agent.css", runs)
	if len(warnings) > 0 {
		panic(fmt.Sprint("the whole look: ", warnings))
	}
	sheet.Hints = agent.Hints()

	return sheet
}
