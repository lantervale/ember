// Package agent is the user-agent sheet written in Go: what every element looks
// like before a program's own sheets (ember#957). It is html's (decision 0305), and
// stands here for the tests inside ui, which html imports. It is written with
// ui/style as a program's rules are, so the engine does not import it.
package agent

import (
	"slices"
	"sync"

	"github.com/lantervale/ember/internal/rules"
)

// home is where a group of rules goes once a program chooses its defaults
// (decision 0299).
type home int

const (
	// forHTML are the standard's rules, for html's defaults.
	forHTML home = iota
	// forGames are ember's choices for a game's screen, for the kit's base.
	forGames
	// forControls are the look of the bare controls, as Chrome draws them, for a
	// set of html's own beside its defaults.
	forControls
	// forLight are the rules only a browser wants, for light.
	forLight
	// forUI are the rules of the boxes ui makes itself, which stay in ui.
	forUI
	// forRoles are the rules of the widgets ui works by their roles, which stay in ui.
	forRoles
)

// group is a run of rules of one home.
type group struct {
	home  home
	rules []rule
}

// groups are the rules every Document starts from. Their order counts: of two
// rules of one weight, the later wins. So the homes stand mixed until each can
// move with nothing drawn otherwise.
func groups() []group {
	return []group{
		{forGames, rootLook()},
		{forHTML, rootColour()},
		{forHTML, boxes()},
		{forHTML, directions()},
		{forHTML, tableBoxes()},
		{forGames, screen()},
		{forHTML, margins()},
		{forHTML, listMarks()},
		{forHTML, quotesAndLines()},
		{forHTML, headings()},
		{forHTML, phrases()},
		{forHTML, oldElements()},
		{forHTML, groupsOfFields()},
		{forHTML, annotations()},
		{forHTML, links()},
		{forGames, code()},
		{forHTML, preformatted()},
		{forControls, fieldAppearance()},
		{forGames, fieldsOfTheirParent()},
		{forControls, gaugeAppearance()},
		{forHTML, embedded()},
		{forControls, controlEdges()},
		{forControls, pressedLooks()},
		{forControls, fieldStates()},
		{forControls, selects()},
		{forControls, listBoxes()},
		{forControls, ticks()},
		{forControls, gauges()},
		{forHTML, disclosures()},
		{forHTML, overlays()},
		{forRoles, closedMenus()},
		{forGames, focusRing()},
		{forUI, drawnByUI()},
	}
}

// browserGroups are the rules that follow groups for a Document whose sheets are
// read as a browser's.
func browserGroups() []group {
	return []group{
		{forLight, browserLook()},
		{forLight, neverDrawn()},
	}
}

// RootFamily is the font every page is written in, for a Document that has none of
// its own.
func RootFamily() []rules.Run { return runs(rootFamily()) }

// Default is the whole look of a game's screen, but for RootFamily: the rules of ui's
// own boxes and of the three sets.
func Default() []rules.Run { return runsOf(groups()) }

// BrowserDefault is what follows Default for a Document whose sheets are read as a
// browser's.
func BrowserDefault() []rules.Run { return runsOf(browserGroups()) }

// Own are the rules of the boxes ui makes itself and of the widgets it works by their
// roles. They stand before the sets a program gives, so a set wins at the same weight:
// [popover] over a drag's box, had ui ever made that box a popover.
func Own() []rules.Run { return runsFor(forRoles, forUI) }

// BrowserOwn is Own for a Document read as a browser's, where a role gives no look.
func BrowserOwn() []rules.Run { return runsFor(forUI) }

// Defaults is html's set of what the standard says elements look like.
//
//nolint:gochecknoglobals // made once, shared by every Document that takes it
var Defaults = sync.OnceValue(func() rules.Stylesheet {
	return rules.NewSet(rules.Set{
		Name:   sheetName,
		Runs:   runsFor(forHTML),
		Family: RootFamily(),
		Hints:  Hints(),
	})
})

// Controls is html's set of the look of the bare controls. It carries what a browser
// alone adds, which a program can't write with ui/style yet (decision 0305).
//
//nolint:gochecknoglobals // made once, shared by every Document that takes it
var Controls = sync.OnceValue(func() rules.Stylesheet {
	return rules.NewSet(rules.Set{
		Name:     sheetName,
		Runs:     runsFor(forControls),
		Browsers: BrowserDefault(),
		Needs:    Defaults(),
	})
})

// Base is ember's choices for a game's screen: what the tests that can't import the
// kit read of its base rules.
//
//nolint:gochecknoglobals // made once, shared by every Document that takes it
var Base = sync.OnceValue(func() rules.Stylesheet {
	return rules.NewSet(rules.Set{
		Name: sheetName,
		Runs: runsFor(forGames),
	})
})

// sheetName is the name the look's rules are found under, as a page's devtools show
// them.
const sheetName = "user-agent.css"

// runsFor are the rules of the homes wanted, in the order of groups.
func runsFor(wanted ...home) []rules.Run {
	var chosen []group
	for _, g := range groups() {
		if slices.Contains(wanted, g.home) {
			chosen = append(chosen, g)
		}
	}

	return runsOf(chosen)
}

func runsOf(all []group) []rules.Run {
	var together []rule
	for _, g := range all {
		together = append(together, g.rules...)
	}

	return runs(together)
}

// runs are given in their order, those of one medium that follow each other in one
// run.
func runs(given []rule) []rules.Run {
	var all []rules.Run
	for _, r := range given {
		last := len(all) - 1
		if last < 0 || all[last].Media != r.media {
			all = append(all, rules.Run{Media: r.media})
			last++
		}
		all[last].Rules = append(all[last].Rules, r.Ruleset)
	}

	return all
}
