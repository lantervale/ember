//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

const (
	propContentVisibility = "content-visibility"
	kwVisible             = "visible"
)

//nolint:gochecknoglobals // content-visibility's keywords
var contentVisibilities = map[string]computed.ContentVisibility{
	kwVisible: computed.ContentVisible,
	kwAuto:    computed.ContentAuto,
	kwHidden:  computed.ContentHidden,
}

// lerpContentVisibility moves between hidden and another value as
// visibility does, the other value shown strictly between the two ends;
// two values neither of them hidden flip halfway.
func lerpContentVisibility(a, b computed.ContentVisibility, t float32) (computed.ContentVisibility, bool) {
	switch {
	case a == b:
		return a, true
	case a != computed.ContentHidden && b != computed.ContentHidden:
		return a, false
	case t <= 0:
		return a, true
	case t >= 1:
		return b, true
	case a == computed.ContentHidden:
		return b, true
	}
	return a, true
}

// contentVisibilityProp is content-visibility, which animates discretely:
// a transition runs on it only with transition-behavior: allow-discrete.
func contentVisibilityProp() engineProp {
	get := func(c *computed.Computed) *computed.ContentVisibility { return &c.ContentVisibility }
	how := interp[computed.ContentVisibility]{lerp: lerpContentVisibility, equal: same[computed.ContentVisibility]}

	p := describedKeyword(get).engine()
	p.anim = how.on(get)
	p.anim.kind = discrete
	return p
}

// contentVisibilityText is content-visibility as getComputedStyle writes it.
func contentVisibilityText(s *computed.Computed) string {
	for word, value := range contentVisibilities {
		if value == s.ContentVisibility {
			return word
		}
	}
	return ""
}

var _ = writes(propContentVisibility, contentVisibilityText, always)
