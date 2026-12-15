package layout //nolint:testpackage // reads the shown text of a run

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/style"
)

func TestTextTransformDrawsWideFormsFullSizeKanaAndMathItalics(t *testing.T) {
	for _, c := range []struct {
		tt         style.TextTransform
		text, want string
	}{
		{style.TextTransform{FullWidth: true}, "x !x", "ｘ　！ｘ"},
		{style.TextTransform{FullWidth: true}, "x \n\t x", "ｘ　ｘ"},
		{style.TextTransform{FullWidth: true}, "   ", "　"},
		{style.TextTransform{FullSizeKana: true}, "ぁっヵｧ", "あつカｱ"},
		{style.TextTransform{Case: style.Uppercase, FullWidth: true}, "ab", "ＡＢ"},
		{style.TextTransform{Case: style.Capitalize, FullSizeKana: true}, "hello ぁ", "Hello あ"},
		{style.TextTransform{Case: style.MathAuto}, "A", "\U0001D434"},
		{style.TextTransform{Case: style.MathAuto}, "h", "ℎ"},
		{style.TextTransform{Case: style.MathAuto}, "Ab", "Ab"},
	} {
		inWord := false
		st := style.Blank()
		st.TextTransform = c.tt

		assert.Equal(t, c.want, shownText(c.text, st, nil, &inWord), c.text)
	}
}
