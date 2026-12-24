package ui

import (
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/ui/css"
	_ "github.com/lantervale/ember/ui/internal/defaultlook" // plugs in what every Document starts from
	"github.com/lantervale/ember/ui/style"
)

// Defaults gives the Document sets of rules that stand under every rule of its
// author, wherever the option stands among the others: what elements look like
// until a stylesheet says otherwise, as a browser's own sheet does for a page.
// They stand after the sheet the engine itself starts from.
//
// Among the sets the heavier rule wins, then the later one, in the order given; a
// second Defaults adds its sets after the first's. So a set that clears what
// another gives, at the same weight, stands before it. What a set gets wrong is in
// Warnings.
func Defaults(sets ...style.Stylesheet) DocumentOption {
	return later(func(d *Document) {
		for _, set := range sets {
			sheet, warns := cascade.Prepare(set)
			for _, w := range warns {
				d.warns = append(d.warns, w)
			}
			d.trans.AddDefault(sheet)
		}
	})
}

// DefaultSheets are the sets Defaults gave the Document as the cascade reads
// them, in order, without the sheet the engine starts from.
func (d *Document) DefaultSheets() []*css.Sheet { return d.trans.Defaults() }
