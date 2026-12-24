//ember:token-free
package css

import (
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/conditions"
)

// What the element answers its reader (answers), besides what it answers a
// late value (late.go).

// reader is what reads a declaration on x, as x stands now: made for each
// reading, never kept.
func (x *ctx) reader() reader {
	return reader{reading: &x.reading, on: x}
}

func (x *ctx) settledCustom(name string) (computed.Custom, bool) {
	return x.c.Customs.Get(name)
}

func (x *ctx) parentCustom(name string) (computed.Custom, bool) {
	return x.parent.Customs.Get(name)
}

func (x *ctx) isRoot() bool { return x.root }

func (x *ctx) dark() bool { return x.c.Dark }

func (x *ctx) registration(name string) *registration {
	return x.env.props.get(name)
}

func (x *ctx) function(name string) *customFunction {
	return x.env.props.function(name)
}

// mediumMatches notes the medium was read, so a change of it styles again
// what asked.
func (x *ctx) mediumMatches(queries *conditions.List) bool {
	x.env.mediaRead = true

	return matches(queries, x.env.media)
}

// path marks the style as the element's own (perNode), as a number drawn for
// the element is no other's.
func (x *ctx) path() string {
	x.perNode = true

	return nodeKey(x.node)
}
