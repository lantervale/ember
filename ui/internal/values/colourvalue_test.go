package values_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/values"
)

func TestAColourValueIsOneOfItsKinds(t *testing.T) {
	t.Parallel()
	red := srgb(1, 0, 0)

	assert.Equal(t, values.PlainColour, values.PlainOf(red).Kind())
	assert.Equal(t, red, values.PlainOf(red).Plain())
	assert.Equal(t, values.WrittenColour, values.WrittenAs(values.Current{}).Kind())
	assert.Equal(t, values.Current{}, values.WrittenAs(values.Current{}).Expr())
	assert.Equal(t, values.CurrentColour, values.CurrentColourValue().Kind())
	assert.Equal(t, values.AutoColour, values.AutoColourValue().Kind())
	assert.Equal(t, values.PlainOf(values.Colour{}), values.ColourValue{}, "the zero value is transparent")
}

func TestAHexColourIsReadByItsDigits(t *testing.T) {
	t.Parallel()

	for digits, want := range map[string]values.Color{
		"f00":      {R: 1, A: 1},
		"0F08":     {G: 1, A: 136.0 / 255},
		"ffce76":   {R: 1, G: 206.0 / 255, B: 118.0 / 255, A: 1},
		"00000000": {},
	} {
		got, err := values.ParseHex(digits)
		require.NoError(t, err, digits)
		assert.Equal(t, want, got, digits)
	}

	for _, digits := range []string{"", "ff", "12345", "ggg", "+1+1+1", "é1", "1234567", "0x1"} {
		_, err := values.ParseHex(digits)
		assert.Error(t, err, digits)
	}
}
