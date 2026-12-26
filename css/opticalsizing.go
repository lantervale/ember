//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

var _ = writes(computed.PropOpticalSizing, opticalSizingText, always)

func opticalSizingText(s *computed.Computed) string {
	if s.NoOpticalSizing {
		return kwNone
	}

	return kwAuto
}
