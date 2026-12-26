package ui

import (
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/ui/style"
)

// Styles gives a Document a program's own sheets written in Go. They stand where those
// of css.CSS and css.Stylesheet do, all in the order of the options, the later winning
// at the same weight, and above every set of Defaults, whatever the weight of its
// rules.
//
//	ui.NewDocument(
//		ui.Defaults(html.Defaults(), kit.Base(), html.Controls()),
//		ui.Styles(buttons, title),
//	)
//
// Defaults is for what elements look like before a program says anything. What a sheet
// gets wrong is in Warnings.
func Styles(sheets ...style.Stylesheet) DocumentOption {
	return later(func(d *Document) {
		for _, given := range sheets {
			read, warnings := cascade.Prepare(given)
			for _, w := range warnings {
				d.warns = append(d.warns, w)
			}

			d.authored = append(d.authored, &Sheet{
				doc:   d,
				name:  given.Name(),
				whole: read,
				inGo:  true,
			})
		}
		d.resheet = true
	})
}
