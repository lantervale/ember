// Package defaultlook is how elements look before a program says anything, as the
// engine reads it: the typed rules of internal/agent, as one sheet. It plugs itself
// into the engine, so a Document given no default set (ui.Defaults) has it, with CSS
// or without. One given a set has the rules of ui's own boxes alone from here.
package defaultlook

import (
	"fmt"
	"slices"
	"sync"

	"github.com/lantervale/ember/internal/agent"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/rules"
)

//nolint:gochecknoglobals // built once and shared by every Document
var (
	game = sync.OnceValue(func() *rules.Sheet {
		return sheetOf(agent.RootFamily(), agent.Default())
	})
	browsers = sync.OnceValue(func() *rules.Sheet {
		return sheetOf(agent.RootFamily(), agent.Default(), agent.BrowserDefault())
	})
	gameOfItsFamily = sync.OnceValue(func() *rules.Sheet {
		return sheetOf(agent.Default())
	})
	browsersOfItsFamily = sync.OnceValue(func() *rules.Sheet {
		return sheetOf(agent.Default(), agent.BrowserDefault())
	})
	ownBoxes = sync.OnceValue(func() *rules.Sheet {
		return ownSheet(agent.Own())
	})
)

//nolint:gochecknoinits // the default look is asked through a plug (decision 0301)
func init() {
	cascade.DefaultLookPlug = asked
}

func asked(by cascade.LookAsked) *rules.Sheet {
	if by.SetsGiven {
		return ownBoxes()
	}

	return Of(by.Browser, by.OwnFamily)
}

// Of is the sheet a Document given no set starts from: a browser's when its sheets are read as
// one's. With ownFamily the Document's initial font-family is its own, and the sheet
// names none for the page, as Chrome's does not, so a page that names none draws in
// it.
func Of(browser, ownFamily bool) *rules.Sheet {
	switch {
	case browser && ownFamily:
		return browsersOfItsFamily()
	case browser:
		return browsers()
	case ownFamily:
		return gameOfItsFamily()
	}

	return game()
}

const agentName = "user-agent.css"

// sheetOf is the sheet of the runs of the default look, in their order, and of
// the attributes that style.
func sheetOf(runs ...[]rules.Run) *rules.Sheet {
	sheet := ownSheet(runs...)
	sheet.Hints = agent.Hints()

	return sheet
}

// ownSheet is the sheet of runs, in their order.
func ownSheet(runs ...[]rules.Run) *rules.Sheet {
	sheet, warns := cascade.SheetOfRuns(agentName, slices.Concat(runs...))
	if len(warns) > 0 {
		panic(fmt.Sprint("ui: the default look: ", warns))
	}

	return sheet
}
