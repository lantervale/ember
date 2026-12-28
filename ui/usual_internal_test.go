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
	all := slices.Concat([]DocumentOption{look}, opts)

	return NewDocument(all...)
}

// noneHeld is a fetcher that holds no font and gets each with get.
func noneHeld(get func(url, sheet string) ([]byte, error)) FontFetcher {
	return func(url, sheet string, _ RequestModifiers) ([]byte, func() ([]byte, error)) {
		return nil, func() ([]byte, error) { return get(url, sheet) }
	}
}
