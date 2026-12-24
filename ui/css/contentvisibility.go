//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

const (
	kwVisible = "visible"
)

//nolint:gochecknoglobals // content-visibility's keywords
var contentVisibilities = map[string]computed.ContentVisibility{
	kwVisible: computed.ContentVisible,
	kwAuto:    computed.ContentAuto,
	kwHidden:  computed.ContentHidden,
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

var _ = writes(computed.PropContentVisibility, contentVisibilityText, always)
