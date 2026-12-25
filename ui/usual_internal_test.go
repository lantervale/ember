package ui

import (
	"slices"

	"github.com/lantervale/ember/internal/agent"
)

// usualDocument is usual.Document for the tests inside the package, which html and the
// kit import.
func usualDocument(opts ...DocumentOption) *Document {
	look := Defaults(
		agent.Defaults(),
		agent.Base(),
		agent.Controls(),
	)
	all := slices.Concat(opts, []DocumentOption{look})

	return NewDocument(all...)
}
