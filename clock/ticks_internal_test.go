package clock

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTicksAreCountedInNanoseconds(t *testing.T) {
	const tenMegahertz = 10_000_000
	const year = 365 * 24 * 3600

	for _, c := range []struct {
		name             string
		ticks, frequency int64
		want             time.Duration
	}{
		{"none", 0, tenMegahertz, 0},
		{"one tick of Windows' usual counter", 1, tenMegahertz, 100},
		{"a second and a half", 15_000_000, tenMegahertz, 1500 * time.Millisecond},
		{"a frequency that divides no second evenly", 3_579_545, 3_579_545, time.Second},
		{"a year, past where ticks times a second overflows", year * tenMegahertz, tenMegahertz, year * time.Second},
	} {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, elapsed(c.ticks, c.frequency))
		})
	}
}
