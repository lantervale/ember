// Package agent is the user-agent sheet written in Go: what every element looks
// like before a program's own sheets (ember#957).
package agent

import "strings"

// home is where a group of rules goes once a program chooses its defaults
// (decision 0299).
type home int

const (
	// forHTML are the standard's rules, for ember/html.
	forHTML home = iota
	// forGames are ember's choices for a game's screen, for the kit's base.
	forGames
	// forLight are Chrome's choices, for light.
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
		{forGames, fieldsOfTheirParent()},
		{forHTML, embedded()},
		{forLight, controlEdges()},
		{forLight, pressedLooks()},
		{forLight, fieldStates()},
		{forLight, selects()},
		{forLight, listBoxes()},
		{forLight, ticks()},
		{forLight, gauges()},
		{forHTML, disclosures()},
		{forHTML, overlays()},
		{forUI, closedMenus()},
		{forGames, focusRing()},
		{forUI, drawnByUI()},
	}
}

// Default is the sheet every Document starts from, as CSS text.
func Default() string {
	var b strings.Builder
	for _, g := range groups() {
		b.WriteString(textOf(g.rules))
	}

	return b.String()
}

// BrowserDefault is what follows Default for a Document whose sheets are read as
// a browser's, as CSS text.
func BrowserDefault() string { return textOf(browserLook()) }

func textOf(rules []rule) string {
	var b strings.Builder
	for _, r := range rules {
		b.WriteString(r.String())
	}

	return b.String()
}
