package ios

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/sysprefs"
	"github.com/lantervale/ember/platform"
)

func TestTheSettingsOfAPhoneAreThoseOfTheProgram(t *testing.T) {
	quiet := settings(2, 2, 2, "fr-FR en-GB")

	assert.Equal(t, sysprefs.System{
		Appearance:   platform.AppearanceDark,
		Motion:       platform.MotionReduced,
		Contrast:     platform.ContrastMore,
		ForcedColors: platform.ForcedColorsNone,
		Languages:    []string{"fr-FR", "en-GB"},
	}, quiet)
}

func TestAPhoneNoSettingOfWhichIsChanged(t *testing.T) {
	plain := settings(1, 1, 1, "en")

	assert.Equal(t, platform.AppearanceLight, plain.Appearance)
	assert.Equal(t, platform.MotionFull, plain.Motion)
	assert.Equal(t, platform.ContrastNoPreference, plain.Contrast)
}

func TestWhatAPhoneDoesNotSayIsUnknown(t *testing.T) {
	assert.Equal(t, platform.AppearanceUnknown, settings(0, 1, 1, "").Appearance)
	assert.Empty(t, settings(0, 1, 1, "").Languages)
}
