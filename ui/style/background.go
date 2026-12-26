package style

import "github.com/lantervale/ember/internal/computed"

// backgroundLonghands are what Background sets, in the order a text writes them
// back.
//
//nolint:gochecknoglobals // a shorthand's longhands, read-only
var backgroundLonghands = []string{
	"background-color", "background-image", computed.PropBackgroundRepeat, computed.PropBackgroundPositionX,
	computed.PropBackgroundPositionY, computed.PropBackgroundSize, computed.PropBackgroundAttachment,
	computed.PropBackgroundOrigin, computed.PropBackgroundClip,
}

// BackgroundValue is what Background is given: one picture, or a keyword of the
// cascade.
type BackgroundValue interface {
	Image | Keyword
}

// Background is all that is drawn behind an element in one call: one picture,
// and the initial value of the rest, so no colour. Background(NoImage) draws
// nothing behind it at all.
//
//go:noinline
func Background[V BackgroundValue](value V) Group {
	picture, isPicture := any(value).(Image)
	group := make(Group, 0, len(backgroundLonghands))
	for _, name := range backgroundLonghands {
		switch {
		case !isPicture:
			group = append(group, declare[Image](name, value))
		case name == "background-image":
			group = append(group, BackgroundImage(picture))
		default:
			group = append(group, declare[Image](name, Initial))
		}
	}

	return group
}
