package paint

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// pictureNamer is a surface that names the pictures begun on it, as
// twod.Canvas.NamePictures does: the GPU's time for each is recorded
// under its name.
type pictureNamer interface {
	NamePictures(name string) string
}

// namePictures names the pictures b begins after b, when the surface
// names pictures and b may begin some, and gives how to put the name and
// the label before back.
func (p *painter) namePictures(b *box.Box, st *computed.Computed) func() {
	n, ok := p.s.(pictureNamer)
	if !ok || b.Kind != box.Element || b.Node == nil || !mayPicture(b, st) {
		return func() {}
	}
	outer := p.label
	p.label = label(b)
	before := n.NamePictures(p.label)
	return func() {
		n.NamePictures(before)
		p.label = outer
	}
}

// because names the pictures begun and shown through effects from now on
// after what makes them, cause (filter, mask, backdrop-filter…), and the
// element whose they are, and gives how to put the name before back.
func (p *painter) because(cause string) func() {
	n, ok := p.s.(pictureNamer)
	if !ok || p.label == "" {
		return func() {}
	}
	before := n.NamePictures(cause + " " + p.label)
	return func() { n.NamePictures(before) }
}

// groupCause is what makes e's group drawn as one picture: its blend, its
// opacity, or its isolation.
func groupCause(mixes bool, alpha float32) string {
	switch {
	case mixes:
		return "mix-blend-mode"
	case alpha < 1:
		return "opacity"
	default:
		return "isolation"
	}
}

// mayPicture reports whether b may draw itself through pictures: a
// filter, a backdrop filter, a mask, a blend, an opacity, a group, or the inline element that holds it.
func mayPicture(b *box.Box, st *computed.Computed) bool {
	return len(st.Filters) > 0 ||
		len(st.BackdropFilters) > 0 ||
		st.Masked() ||
		st.BlendMode != computed.BlendNormal ||
		st.Opacity < 1 ||
		b.Group ||
		heldApart(b)
}

// label names b's element as a selector would: its tag, then its id, or
// its classes when it has none.
func label(b *box.Box) string {
	n := b.Node
	name := dom.TagOf(n).String()
	if id := n.ID(); id != "" {
		return name + "#" + id
	}
	classes := dom.ClassNames(n)
	if len(classes) == 0 {
		return name
	}
	return name + "." + strings.Join(classes, ".")
}

// timing starts timing b's stacking context for Timed, when b is an
// element's, and gives what ends it; nil when nothing times it.
func (p *painter) timing(b *box.Box) func() {
	if p.profile == nil || p.probing || b.Kind != box.Element || b.Node == nil {
		return nil
	}
	return p.profile(b.Node)
}

// attribute names the pictures b begins after it and times its stacking
// context for Timed, and gives what ends both.
func (p *painter) attribute(b *box.Box, st *computed.Computed) func() {
	if p.probing {
		return func() {}
	}

	unname := p.namePictures(b, st)
	done := p.timing(b)
	return func() {
		if done != nil {
			done()
		}
		unname()
	}
}
