package conditions

import "github.com/lantervale/ember/ui/internal/computed"

// Axes are the axes a container answers size queries on, or those a
// condition's size features read.
type Axes uint8

const (
	InlineAxis Axes = 1 << iota
	BlockAxis
	bothAxes = InlineAxis | BlockAxis
)

// AxesOf are the axes a container of the type answers on.
func AxesOf(t computed.ContainerType) Axes {
	switch t {
	case computed.ContainerInlineSize:
		return InlineAxis
	case computed.ContainerSize:
		return bothAxes
	case computed.ContainerNormal:
	}

	return 0
}

// Subject is what a condition is answered for: the viewport, or a query
// container's content box, whose sizes are known on its sized axes.
type Subject struct {
	medium Media
	sized  Axes
	reader Reader
	// vars are the container's custom properties.
	vars computed.Customs
	// scroll is a scroll-state container's state, nil for any other;
	// rtl its direction.
	scroll *ScrollState
	rtl    bool
}

// Viewport is the medium m, its lengths read by r.
func Viewport(m Media, r Reader) Subject {
	return Subject{medium: m, sized: bothAxes, reader: r}
}

// Container is what a query asks of a container of the style st, its lengths
// and its custom properties read by r. It answers no size until Sized, and no
// scroll state until Scrolled.
func Container(st *computed.Computed, r Reader) Subject {
	return Subject{
		reader: r,
		vars:   st.Customs,
		rtl:    st.Dir == computed.RTL,
	}
}

// Sized gives s the content box its last layout left it, answered on axes.
func (s *Subject) Sized(width, height float32, axes Axes) {
	s.medium = Media{Width: width, Height: height}
	s.sized = axes
}

// Scrolled gives s the scroll state it answers.
func (s *Subject) Scrolled(state ScrollState) { s.scroll = &state }
