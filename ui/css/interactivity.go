package css

import "github.com/lantervale/ember/ui/internal/style"

const propInteractivity = "interactivity"

var _ = writes(propInteractivity, interactivityText, always)

//nolint:gochecknoglobals // the keywords of interactivity
var interactivityWords = []string{kwAuto, "inert"}

// interactivityText is interactivity as getComputedStyle writes it:
// auto until a declaration says inert.
func interactivityText(s *style.Computed) string {
	if s.Interactivity == "" {
		return kwAuto
	}
	return s.Interactivity
}
