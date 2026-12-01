package css

import "github.com/lantervale/ember/ui/internal/style"

const (
	propContentVisibility = "content-visibility"
	kwVisible             = "visible"
)

//nolint:gochecknoglobals // content-visibility's keywords
var contentVisibilities = map[string]style.ContentVisibility{
	kwVisible: style.ContentVisible,
	kwAuto:    style.ContentAuto,
	kwHidden:  style.ContentHidden,
}

// lerpContentVisibility moves between hidden and another value as
// visibility does, the other value shown strictly between the two ends;
// two values neither of them hidden flip halfway.
func lerpContentVisibility(a, b style.ContentVisibility, t float32) (style.ContentVisibility, bool) {
	switch {
	case a == b:
		return a, true
	case a != style.ContentHidden && b != style.ContentHidden:
		return a, false
	case t <= 0:
		return a, true
	case t >= 1:
		return b, true
	case a == style.ContentHidden:
		return b, true
	}
	return a, true
}

// contentVisibilityProp is content-visibility, which animates discretely:
// a transition runs on it only with transition-behavior: allow-discrete.
func contentVisibilityProp() prop {
	get := func(c *style.Computed) *style.ContentVisibility { return &c.ContentVisibility }
	how := interp[style.ContentVisibility]{lerp: lerpContentVisibility, equal: same[style.ContentVisibility]}

	p := keyword(get, contentVisibilities)
	p.anim = how.on(get)
	p.anim.kind = discrete
	return p
}

// contentVisibilityText is content-visibility as getComputedStyle writes it.
func contentVisibilityText(s *style.Computed) string {
	for word, value := range contentVisibilities {
		if value == s.ContentVisibility {
			return word
		}
	}
	return ""
}

var _ = writes(propContentVisibility, contentVisibilityText, always)
