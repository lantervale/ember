// Package usual makes the Documents of ember's own tests and test pages, with the look
// a program usually gives: what HTML says of its elements, the kit's base and the look
// of bare controls. The sets are named here alone, so the day they change one file does.
// A program or an example writes them out itself, as its reader has to.
package usual

import (
	"slices"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/kit"
)

// Document is a Document of opts with the usual look under them.
func Document(opts ...ui.DocumentOption) *ui.Document {
	look := ui.Defaults(
		html.Defaults(),
		kit.Base(),
		html.Controls(),
	)
	all := slices.Concat([]ui.DocumentOption{look}, opts)

	return ui.NewDocument(all...)
}
