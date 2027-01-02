package computed_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func capsRuns(c computed.FontCaps, size float32, text string) []string {
	var out []string
	for _, r := range (computed.Font{Size: size, Caps: c}).SmallCaps(text) {
		out = append(out, r.Text+"@"+map[bool]string{true: "small", false: "full"}[r.Font.Size < size])
	}
	return out
}

func TestSmallCapsMakeLowercaseLettersSmallCapitals(t *testing.T) {
	assert.Equal(t, []string{"H@full", "ELLO@small", " W@full", "ORLD@small", " @full", "STRASSE@small"},
		capsRuns(computed.SmallCaps, 16, "Hello World straße"), "spaces as they are, ß as SS")
	assert.Equal(t, []string{"H@small", "ELLO@small", ", 42@small"},
		capsRuns(computed.AllSmallCaps, 16, "Hello, 42"), "parted where the case changes")
	assert.Equal(t, []string{"T@small", "he@full", " Q@small", "uick@full"}, capsRuns(computed.Unicase, 16, "The Quick"))
	assert.Nil(t, (computed.Font{Size: 16, Caps: computed.TitlingCaps}).SmallCaps("Titling"), "not synthesised")
	assert.Nil(t, (computed.Font{Size: 16}).SmallCaps("Plain"))
}

func TestAMarkStaysWithItsLetterInSmallCapitals(t *testing.T) {
	const accented = "Cafe\u0301s, E\u0301te"

	assert.Equal(t, []string{"C@full", "AFE\u0301S@small", ", E\u0301@full", "TE@small"},
		capsRuns(computed.SmallCaps, 16, accented))
	assert.Equal(t, []string{"C@small", "AFE\u0301S@small", ", E\u0301@small", "TE@small"},
		capsRuns(computed.AllSmallCaps, 16, accented))
}

func TestASmallCapitalIsSeventyPercentRoundedToAWholeSize(t *testing.T) {
	for size, want := range map[float32]float32{16: 11, 20: 14, 18: 13, 15: 11} {
		runs := (computed.Font{Size: size, Caps: computed.AllSmallCaps}).SmallCaps("a")
		assert.Equal(t, want, runs[0].Font.Size, "%v", size)
		assert.Equal(t, computed.NormalCaps, runs[0].Font.Caps)
	}
}
