// Package agent is the user-agent sheet written in Go: what every element looks
// like before a program's own sheets (ember#957).
package agent

import "github.com/lantervale/ember/internal/rules"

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
		{forUI, closedMenus()},
		{forGames, focusRing()},
		{forUI, drawnByUI()},
	}
}

// browserGroups are the rules that follow groups for a Document whose sheets are
// read as a browser's.
func browserGroups() []group {
	return []group{
		{forLight, browserLook()},
	}
}

// Part is a run of rules of the default look: written in Go or, until their values
// are typed, in CSS text. One of the two is set.
type Part struct {
	Rules []rules.Rule
	Text  string
}

// RootFamily is the font every page is written in, for a Document that has none of
// its own.
func RootFamily() []Part { return parts(rootFamily()) }

// Default is what every Document starts from.
func Default() []Part { return partsOf(groups()) }

// BrowserDefault is what follows Default for a Document whose sheets are read as a
// browser's.
func BrowserDefault() []Part { return partsOf(browserGroups()) }

func partsOf(all []group) []Part {
	var together []rule
	for _, g := range all {
		together = append(together, g.rules...)
	}

	return parts(together)
}

// parts are given in their order, those of one kind that follow each other in one
// part.
func parts(given []rule) []Part {
	var all []Part
	for _, r := range given {
		inGo, typed := r.typed()
		last := len(all) - 1
		switch {
		case typed && last >= 0 && all[last].Text == "":
			all[last].Rules = append(all[last].Rules, inGo)
		case typed:
			all = append(all, Part{Rules: []rules.Rule{inGo}})
		case last >= 0 && all[last].Text != "":
			all[last].Text += r.String()
		default:
			all = append(all, Part{Text: r.String()})
		}
	}

	return all
}
