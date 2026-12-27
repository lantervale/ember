package ios

import (
	"strings"

	"github.com/lantervale/ember/internal/sysprefs"
	"github.com/lantervale/ember/platform"
)

// settings are the user's as UIKit gives them: numbers that are platform's own, 0 for what it
// does not say, and the languages parted by a space, the first preferred. iOS forces no
// colours, and does not say which it selects text in.
func settings(appearance, motion, contrast int, languages string) sysprefs.System {
	return sysprefs.System{
		Appearance:   platform.Appearance(appearance),
		Motion:       platform.Motion(motion),
		Contrast:     platform.Contrast(contrast),
		ForcedColors: platform.ForcedColorsNone,
		Languages:    strings.Fields(languages),
	}
}
