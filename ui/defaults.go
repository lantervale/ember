package ui

import (
	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/style"
)

// Defaults gives the Document sets of rules that stand under every rule of its
// author, wherever the option stands among the others: what elements look like
// until a stylesheet says otherwise, as a browser's own sheet does for a page.
// Among the sets the heavier rule wins, then the later one, in the order given; a
// second Defaults adds its sets after the first's. They stand after the sheet
// the engine itself starts from. What a set gets wrong is in Warnings.
func Defaults(sets ...style.Stylesheet) DocumentOption {
	return later(func(d *Document) {
		for _, set := range sets {
			sheet, warns := css.Prepare(set)
			for _, w := range warns {
				d.warns = append(d.warns, w)
			}
			d.trans.AddDefault(sheet)
		}
	})
}
