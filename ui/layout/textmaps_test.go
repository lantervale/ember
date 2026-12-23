package layout //nolint:testpackage // reads the shown text of a run

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
)

func TestTextTransformDrawsWideFormsFullSizeKanaAndMathItalics(t *testing.T) {
	for _, c := range []struct {
		tt         computed.TextTransform
		text, want string
	}{
		{computed.TextTransform{FullWidth: true}, "x !x", "ｘ　！ｘ"},
		{computed.TextTransform{FullWidth: true}, "x \n\t x", "ｘ　ｘ"},
		{computed.TextTransform{FullWidth: true}, "   ", "　"},
		{computed.TextTransform{FullSizeKana: true}, "ぁっヵｧ", "あつカｱ"},
		{computed.TextTransform{Case: computed.Uppercase, FullWidth: true}, "ab", "ＡＢ"},
		{computed.TextTransform{Case: computed.Capitalize, FullSizeKana: true}, "hello ぁ", "Hello あ"},
		{computed.TextTransform{Case: computed.MathAuto}, "A", "\U0001D434"},
		{computed.TextTransform{Case: computed.MathAuto}, "h", "ℎ"},
		{computed.TextTransform{Case: computed.MathAuto}, "Ab", "Ab"},
	} {
		inWord := false
		st := computed.Blank()
		st.TextTransform = c.tt

		assert.Equal(t, c.want, shownText(c.text, st, nil, &inWord), c.text)
	}
}
