package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/rules"
)

func TestKeyframesKeepTheirNameAndTheirFramesInOrder(t *testing.T) {
	fade := rules.NewDeclaration(rules.Parts{Name: "opacity"})
	first := rules.NewKeyframe(0, []rules.Declaration{fade})
	last := rules.NewKeyframe(1, nil)

	pulse := rules.NewKeyframes("pulse", []rules.Keyframe{first, last})

	assert.Equal(t, "pulse", pulse.Name())
	assert.Equal(t, []rules.Keyframe{first, last}, pulse.Frames())
}

func TestAKeyframeIsTheDeclarationsOfOneOffset(t *testing.T) {
	fade := rules.NewDeclaration(rules.Parts{Name: "opacity"})

	half := rules.NewKeyframe(0.5, []rules.Declaration{fade})

	assert.InDelta(t, 0.5, half.At(), 0)
	assert.Equal(t, []rules.Declaration{fade}, half.Declarations())
}

func TestAPositionTryKeepsItsNameAndItsDeclarations(t *testing.T) {
	top := rules.NewDeclaration(rules.Parts{Name: "top"})

	above := rules.NewPositionTry("--above", []rules.Declaration{top})

	assert.Equal(t, "--above", above.Name())
	assert.Equal(t, []rules.Declaration{top}, above.Declarations())
}
