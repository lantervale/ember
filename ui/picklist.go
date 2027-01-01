package ui

import (
	"slices"
	"strings"
	"unicode"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/control"
	"github.com/lantervale/ember/ui/paint"
)

// A grid and a listbox are lists the player picks one of: the rows of a table, the options of a
// sidebar. What is here is the same for both.

// picks are what the player can pick of list, what shows and is not dimmed, in tree order, and the
// place among them of the one that is, -1 for none.
func picks(list *Node) ([]*Node, int) {
	all := listOptions
	if isGrid(list) {
		all = gridRows
	}

	var live []*Node
	at := -1
	for _, n := range all(list) {
		if ariaDisabled(n) || !hasWidth(n) {
			continue
		}
		if ariaSelected(n) {
			at = len(live)
		}
		live = append(live, n)
	}

	return live, at
}

// pick selects n of list as the player does and scrolls it into view.
func (d *Document) pick(list, n *Node) {
	selects, reveal := selectOption, func() { d.reveal(n, false) }
	if isGrid(list) {
		selects, reveal = selectRow, func() { d.revealRow(list, n) }
	}

	if selects(list, n) {
		d.fire(list, control.Changed)
	}
	reveal()
}

// pagePick picks what is a page of list further down, or up: the furthest line that leaves the one
// picked in view of what scrolls them, on it the nearest across. Without one picked it is the first.
func (d *Document) pagePick(list *Node, down bool) {
	live, at := picks(list)
	if len(live) == 0 || d.tree == nil {
		return
	}
	if at < 0 {
		d.pick(list, live[0])
		return
	}
	from := d.tree.Of[live[at]]
	if from == nil {
		return
	}

	start := from.Rect()
	page := d.pageOf(list, live[at])
	best, bestLine, bestAcross := at, float32(0), float32(0)
	for i, n := range live {
		b := d.tree.Of[n]
		if b == nil {
			continue
		}
		r := b.Rect()
		line := r.Y - start.Y
		if !down {
			line = -line
		}
		if line <= 0 || line > page {
			continue
		}
		across := abs32(r.Center().X - start.Center().X)
		if line > bestLine || line == bestLine && across < bestAcross {
			best, bestLine, bestAcross = i, line, across
		}
	}
	if best == at {
		// a line taller than the page: the next one
		best = d.nearestOnLine(live, at, down)
	}

	d.pick(list, live[best])
}

// pageOf is how far a page of list goes: the height of what scrolls n less the titles stuck over
// the rows and n itself, or of the window when nothing scrolls it.
func (d *Document) pageOf(list, n *Node) float32 {
	b := d.tree.Of[n]
	port := geom.Rect{H: d.viewport.H}
	if scrollers := scrollContainersRound(b); len(scrollers) > 0 {
		s := scrollers[0]
		port = portOf(s, paint.BarsOf(s, origin(s)))
	}
	if isGrid(list) {
		port.H -= d.stuckTitles(list)
	}

	return port.H - b.Rect().H
}

// letters is what the player typed in a list, to find what starts with it.
type letters struct {
	list  *Node
	typed string
	at    float32
}

// spells reports whether a name of list is being typed: a letter came less than a second ago.
func (d *Document) spells(list *Node) bool {
	const pause = 1

	return list != nil && d.letters.list == list && d.clock-d.letters.at <= pause
}

// typedPick picks what of list starts with the text typed: the letters typed within a second of
// each other, or the next that starts with one typed again and again, any case. A space is one of
// them once a name is begun.
func (d *Document) typedPick(list *Node, text []rune) {
	for _, r := range text {
		begun := d.spells(list)
		if unicode.IsControl(r) || unicode.IsSpace(r) && !begun {
			continue
		}
		if !begun {
			d.letters = letters{list: list}
		}
		d.letters.typed += string(unicode.ToLower(r))
		d.letters.at = d.clock
		d.pickStarting(list, d.letters.typed)
	}
}

// pickStarting picks the next of list whose text starts with typed, the one picked included while
// it goes on being spelt.
func (d *Document) pickStarting(list *Node, typed string) {
	live, at := picks(list)
	want, first := typed, at
	if letter := []rune(typed)[:1]; strings.Trim(typed, string(letter)) == "" {
		want, first = string(letter), at+1
	}

	ordered := slices.Concat(live[max(first, 0):], live[:max(first, 0)])
	for _, n := range ordered {
		if strings.HasPrefix(strings.ToLower(d.pickText(n)), want) {
			d.pick(list, n)
			return
		}
	}
}

// pickText is what a letter finds n by: a row's first cell, an option's aria-label or text.
func (d *Document) pickText(n *Node) string {
	if isRow(n) {
		return firstCellText(n, d.shown)
	}

	return strings.TrimSpace(menuLabel(n, d.shown))
}
