package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/style"
)

func TestAColourWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"color: rgb(255, 206, 118)":                style.Color(style.RGB(255, 206, 118)),
		"color: rgba(0, 0, 0, 0.5)":                style.Color(style.RGBA(0, 0, 0, 0.5)),
		"color: rgb(58, 51, 44)":                   style.Color(style.Hex("#3a332c")),
		"color: currentcolor":                      style.Color(style.CurrentColor),
		"color: inherit":                           style.Color(style.Inherit),
		"background-color: rgba(0, 0, 0, 0)":       style.BackgroundColor(style.Transparent),
		"background-color: rgba(255, 0, 0, 0.533)": style.BackgroundColor(style.RGBA(255, 0, 0, 0.533)),
		"background-color: currentcolor":           style.BackgroundColor(style.CurrentColor),
		"background-color: revert":                 style.BackgroundColor(style.Revert),
	})
}

// A hex colour is the same value from Go as from a text, whose own form is rgb().
func TestAHexColourInGoIsTheOneOfItsText(t *testing.T) {
	t.Parallel()

	for _, hex := range []string{"#ffce76", "#FC7", "#fc78", "#ffce7680"} {
		written, warns := css.ParseInline("color: " + hex)
		require.Empty(t, warns)
		writtenValue, _ := written[0].Specified()

		typed := style.Color(style.Hex(hex))
		value, read := typed.Specified()

		assert.True(t, read, hex)
		assert.Equal(t, writtenValue, value, hex)
	}
}
