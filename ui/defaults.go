package ui

import (
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

// Defaults gives the Document sets of rules that stand under every rule of its
// author, wherever the option stands among the others: what elements look like
// until a stylesheet says otherwise, as a browser's own sheet does for a page.
//
//	ui.Defaults(html.Defaults(), kit.Base(), html.Controls())
//
// Those three are the whole look: what HTML says of its elements, what a game's screen
// wants, and the look of bare controls. A Document has the sets it is given and no other
// rule, but for those of the boxes ui draws itself (decision 0305). One without
// html.Defaults draws every element as a line of text, those a page hides among them.
//
// html.Controls corrects what html.Defaults says: NewDocument panics where that is not
// given before it. A Document given no Defaults at all has a warning;
// Defaults() of no set says that is meant.
//
// Among the sets the heavier rule wins, then the later one, in the order given; a
// second Defaults adds its sets after the first's. So a set that clears what
// another gives, at the same weight, stands before it: kit.Base before html.Controls.
// What a set gets wrong is in Warnings.
//
// The sets are a program's base and not a page's rule: a border or a background they give a
// field, a select or a button leaves it its own frame (decision 0324).
func Defaults(sets ...style.Stylesheet) DocumentOption {
	return later(func(d *Document) {
		d.lookGiven = true
		d.look = append(d.look, sets...)
		for _, set := range sets {
			for _, w := range d.trans.AddDefault(set) {
				d.warns = append(d.warns, w)
			}
		}
	})
}

// DefaultSheets are the sets Defaults gave the Document as the cascade reads
// them, in order, without the rules of ui's own boxes: a set of html may be read as
// two sheets, as part of it depends on the Document.
func (d *Document) DefaultSheets() []*rules.Sheet { return d.trans.Defaults() }
