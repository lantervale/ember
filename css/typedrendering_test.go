package css_test

import (
	"testing"

	"github.com/lantervale/ember/ui/style"
)

// renderingDeclarations are the ways a picture is scaled, by the text of each.
func renderingDeclarations() map[string]style.Declaration {
	return map[string]style.Declaration{
		"image-rendering: auto":      style.ImageRendering(style.ImageRenderingAuto),
		"image-rendering: pixelated": style.ImageRendering(style.ImageRenderingPixelated),
		"image-rendering: inherit":   style.ImageRendering(style.Inherit),
		"image-rendering: initial":   style.ImageRendering(style.Initial),
	}
}

func TestThePicturesScalingWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, renderingDeclarations())
}
