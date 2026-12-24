//ember:token-free
package css

import "github.com/lantervale/ember/internal/rules"

// defaultLookPlug is the sheet under every other: how elements look before a
// program says anything, a browser's with browser, naming no family for the
// page with ownFamily. The computation names no element, so what names them
// gives it; without it elements keep their initial values.
//
//nolint:gochecknoglobals // a plug, set once as the program starts
var defaultLookPlug = noLook

func noLook(_, _ bool) *rules.Sheet { return &rules.Sheet{} }
