package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAComputedNumberIsWrittenWithSixSignificantDigitsAsChrome(t *testing.T) {
	for v, want := range map[float32]string{
		0.50000018:   "0.5",
		0.1234567:    "0.123457",
		0.000123457:  "0.000123457",
		0.0000123457: "1.23457e-05",
		123456.7:     "123457",
		1234567:      "1.23457e+06",
		100000:       "100000",
		1000000:      "1e+06",
		-0.5:         "-0.5",
		37.795277:    "37.7953",
		164:          "164",
	} {
		assert.Equal(t, want, decimal(v), "%v", v)
	}
	negativeZero := float32(0)
	negativeZero *= -1
	assert.Equal(t, "0", decimal(negativeZero), "no negative zero")
	assert.Equal(t, "37.7953px", pixels(37.795277), "a length")
	assert.Equal(t, "0px", pixels(float64(negativeZero)), "no negative zero length")
}
