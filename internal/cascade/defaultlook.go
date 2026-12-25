package cascade

import "github.com/lantervale/ember/internal/rules"

// LookAsked is what a Document says of the look it starts from.
type LookAsked struct {
	// Browser is set where its sheets are read as a browser's.
	Browser bool
	// OwnFamily is set where it has an initial family of its own: the look then names
	// none for the page.
	OwnFamily bool
	// SetsGiven is set where the program gave the default sets itself (ui.Defaults).
	SetsGiven bool
}

// DefaultLookPlug is the sheet under every other: how elements look before a
// program says anything. The computation names no element, so what names them gives
// it; without it elements keep their initial values.
//
//nolint:gochecknoglobals // a plug, set once as the program starts
var DefaultLookPlug = noLook

func noLook(LookAsked) *rules.Sheet { return &rules.Sheet{} }
