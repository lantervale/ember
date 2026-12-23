//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

const propOpticalSizing = "font-optical-sizing"

var _ = writes(propOpticalSizing, opticalSizingText, always)

func opticalSizingText(s *computed.Computed) string {
	if s.NoOpticalSizing {
		return kwNone
	}

	return kwAuto
}
