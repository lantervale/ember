package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/css"
)

func TestABorderIsWrittenWithoutItsInitialParts(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		widths, styles, colours [4]string
		picture                 string
		want                    string
	}{
		"whole":             {four("1px"), four("solid"), four("red"), "none", "1px solid red"},
		"of its colour":     {four("1px"), four("solid"), four("currentcolor"), "none", "1px solid"},
		"of a style alone":  {four("medium"), four("solid"), four("currentcolor"), "none", "solid"},
		"none":              {four("medium"), four("none"), four("currentcolor"), "none", ""},
		"of two widths":     {[4]string{"1px", "2px", "1px", "2px"}, four("solid"), four("red"), "none", ""},
		"round one side":    {four("1px"), [4]string{"solid", "none", "none", "none"}, four("red"), "none", ""},
		"drawn by an image": {four("1px"), four("solid"), four("red"), `url("a.png")`, ""},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var longhands []string
			longhands = append(longhands, test.widths[:]...)
			longhands = append(longhands, test.styles[:]...)
			longhands = append(longhands, test.colours[:]...)
			longhands = append(longhands, test.picture, "100%", "1", "0", "stretch")

			assert.Equal(t, test.want, css.ShorthandOf("border", longhands))
		})
	}
}

func TestASideOfABorderIsWrittenWithoutItsInitialParts(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "1px solid", css.ShorthandOf("border-left", []string{"1px", "solid", "currentcolor"}))
	assert.Equal(t, "red", css.ShorthandOf("border-top", []string{"medium", "none", "red"}))
	assert.Empty(t, css.ShorthandOf("border-top", []string{"medium", "none", "currentcolor"}))
}

// four is value on each side.
func four(value string) [4]string {
	return [4]string{value, value, value, value}
}
