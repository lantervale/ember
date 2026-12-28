package kit

import (
	"slices"

	"github.com/lantervale/ember/internal/agent"
	"github.com/lantervale/ember/ui"
)

// NewDocument is a Document with the look a program of the kit starts from, and the
// program's own options after it, so that they can change it:
//
//	ui.NewDocument(
//		ui.Defaults(html.Defaults(), kit.Base(), html.Controls()),
//		kit.Theme(),
//		options...,
//	)
//
// The two sets of html are the same rules html gives, written once in ember's own
// package, so a program that builds with the kit alone links no html.
func NewDocument(options ...ui.DocumentOption) *ui.Document {
	look := ui.Defaults(
		agent.Defaults(),
		Base(),
		agent.Controls(),
	)
	theme := Theme()
	own := []ui.DocumentOption{look, theme}
	all := slices.Concat(own, options)

	return ui.NewDocument(all...)
}
