package css //nolint:testpackage // reads shown styles off dom with the package's test helpers

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// addedClip is the clip-path of an element whose animation adds over to its own under.
func addedClip(t *testing.T, under, over string) string {
	t.Helper()
	sheet := `
		@keyframes add { from { clip-path: OVER } to { clip-path: OVER } }
		div { clip-path: UNDER; animation: add 1s linear; animation-composition: add }
	`
	tr, _, d, _ := animationPage(t, strings.NewReplacer("UNDER", under, "OVER", over).Replace(sheet))
	tr.Step(0.5)

	return ClipPathCSS(shown(d).ClipPath)
}

func TestShapesAlikeAddUpValueByValue(t *testing.T) {
	for _, tc := range [][3]string{
		{"ellipse(10px 20px at 30px 40px)", "ellipse(40px 30px at 20px 10px)", "ellipse(50px 50px at 50px 50px)"},
		{"inset(1px 2px round 10px)", "inset(3px round 5px)", "inset(4px 5px round 15px)"},
		{"polygon(evenodd, 10px 20px)", "polygon(evenodd, 30px 40px)", "polygon(evenodd, 40px 60px)"},
	} {
		assert.Equal(t, tc[2], addedClip(t, tc[0], tc[1]), "%s + %s", tc[0], tc[1])
	}
}

func TestAShapeAddedToOneOfAnotherKindReplacesIt(t *testing.T) {
	assert.Equal(t, "inset(5px)", addedClip(t, "circle(10px)", "inset(5px)"))
}
