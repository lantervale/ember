package conditions

// The names of a scroll state's features.
const (
	Stuck       = "stuck"
	Scrollable  = "scrollable"
	WasScrolled = "scrolled"
	Snapped     = "snapped"
)

// scrollAnswer answers c, a question about a scroll state, for s.
func (c *Condition) scrollAnswer(s *Subject) answer {
	if s.scroll == nil {
		return unknown
	}

	var on Sides
	switch c.name {
	case Stuck:
		on = s.scroll.Stuck
	case Scrollable:
		on = s.scroll.Scrollable
	case WasScrolled:
		on = s.scroll.Scrolled
	case Snapped:
		return c.snappedAnswer(s.scroll.Snapped)
	}

	switch c.word {
	case "":
		return answerOf(on != 0)
	case none:
		return answerOf(on == 0)
	}

	return answerOf(on&sidesOf(c.word, s.rtl) != 0)
}

// snappedAnswer answers for an area snapped on axes.
func (c *Condition) snappedAnswer(axes SnapAxes) answer {
	switch c.word {
	case "":
		return answerOf(axes != 0)
	case none:
		return answerOf(axes == 0)
	case "x", "inline":
		return answerOf(axes&SnappedX != 0)
	case "y", "block":
		return answerOf(axes&SnappedY != 0)
	}

	return answerOf(axes == SnappedX|SnappedY)
}

// sidesOf are the physical sides a scroll state's word names on a horizontal
// container, right to left when rtl.
func sidesOf(word string, rtl bool) Sides {
	start, end := SideLeft, SideRight
	if rtl {
		start, end = end, start
	}

	switch word {
	case "top", "block-start":
		return SideTop
	case "bottom", "block-end":
		return SideBottom
	case "left":
		return SideLeft
	case "right":
		return SideRight
	case "inline-start":
		return start
	case "inline-end":
		return end
	case "x", "inline":
		return SideLeft | SideRight
	case "y", "block":
		return SideTop | SideBottom
	}

	return 0
}
