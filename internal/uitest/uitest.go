// Package uitest is what a test outside ui, and the helpers it runs, reach of
// a Document that no program should: hooks ui sets once, as fonts.Of and
// those of ui/internal/assets, which a package outside ui cannot import.
package uitest

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
)

// Medium is the medium the Document answers @media for.
var Medium func(doc any) conditions.Media //nolint:gochecknoglobals // a hook ui sets

// Pin holds n in the state s, hovered, active or focused, until the Document is
// laid out again, so that a test styles it as a pointer or the focus would.
var Pin func(doc any, n *dom.Node, s dom.State) //nolint:gochecknoglobals // a hook ui sets

// Scale sets the device pixels a point of the Document's text is drawn at, which
// rounds its font metrics as a display of that scale does.
var Scale func(doc any, pixels float32) //nolint:gochecknoglobals // a hook ui sets

// Parts are the parts columns cut n's box into, each in the box's own space,
// none for a box that is whole.
var Parts func(doc any, n *dom.Node) []geom.Rect //nolint:gochecknoglobals // a hook ui sets
