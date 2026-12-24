// Package defaultlook is how elements look before a program says anything, as the
// engine reads it: the typed rules of ui/internal/agent, as one sheet. It plugs
// itself into the engine, so a program that has ui has it, with CSS or without.
package defaultlook

import (
	"fmt"
	"slices"
	"sync"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/internal/agent"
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
)

//nolint:gochecknoinits // the default look is asked through a plug (decision 0301)
func init() {
	cascade.DefaultLookPlug = Of
}

// Of is the sheet a Document starts from: a browser's when its sheets are read as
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
func sheetOf(runs ...[]agent.Part) *rules.Sheet {
	sheet := &rules.Sheet{Name: agentName, Hints: agent.Hints()}
	for _, part := range slices.Concat(runs...) {
		read, warns := partOf(part)
		if len(warns) > 0 {
			panic(fmt.Sprint("ui: the default look: ", warns))
		}
		appendRules(sheet, read)
	}

	return sheet
}

// partOf is the sheet of part alone, its rules in its @media.
func partOf(part agent.Part) (*rules.Sheet, []rules.Warning) {
	sheet, warns := cascade.SheetOf(agentName, part.Rules...)
	if part.Media != nil {
		sheet.Media = append(sheet.Media, part.Media)
		for i := range sheet.Rules {
			sheet.Rules[i].Media = []int{len(sheet.Media) - 1}
		}
	}

	return sheet, warns
}

// appendRules puts the style rules of read after those of sheet, in the @media
// rules they stand in.
func appendRules(sheet, read *rules.Sheet) {
	before := len(sheet.Media)
	for _, r := range read.Rules {
		media := make([]int, len(r.Media))
		for i, at := range r.Media {
			media[i] = before + at
		}
		r.Media = media
		sheet.Rules = append(sheet.Rules, r)
	}
	sheet.Media = append(sheet.Media, read.Media...)
}
