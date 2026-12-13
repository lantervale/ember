package paint

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/style"
)

// pictureNamer is a surface that names the pictures begun on it, as
// twod.Canvas.NamePictures does: the GPU's time for each is recorded
// under its name.
type pictureNamer interface {
	NamePictures(name string) string
}

// namePictures names the pictures b begins after b, when the surface
// names pictures and b may begin some, and gives how to put the name
// before back.
func (p *painter) namePictures(b *box.Box, st *style.Computed) func() {
	n, ok := p.s.(pictureNamer)
	if !ok || b.Kind != box.Element || b.Node == nil || !mayPicture(b, st) {
		return func() {}
	}
	before := n.NamePictures(label(b))
	return func() { n.NamePictures(before) }
}

// mayPicture reports whether b may draw itself through pictures: a
// filter, a backdrop filter, a mask, a blend, an opacity or a group.
func mayPicture(b *box.Box, st *style.Computed) bool {
	return len(st.Filters) > 0 ||
		len(st.BackdropFilters) > 0 ||
		st.Masked() ||
		st.BlendMode != style.BlendNormal ||
		st.Opacity < 1 ||
		b.Group
}

// label names b's element as a selector would: its tag, then its id, or
// its classes when it has none.
func label(b *box.Box) string {
	n := b.Node
	name := n.Tag().String()
	if id := n.ID(); id != "" {
		return name + "#" + id
	}
	classes := n.Classes()
	if len(classes) == 0 {
		return name
	}
	return name + "." + strings.Join(classes, ".")
}
