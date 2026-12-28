//go:build gpu

package gpu //nolint:testpackage // white-box: drives the renderer's unexported passes

import "testing"

// A repeating gradient reads one period of its ramp round and round: a
// linear one's stripes and blends repeat along its line, a radial one's
// rings out from its centre, a conic one's sectors round it, and a
// period starting past the line's start repeats from where it stands.
func TestARepeatingGradientReadsItsPeriodRoundAndRound(t *testing.T) {
	img := gradientPage(t, "repeating-linear-gradient(to right, #000 0 20px, #fff 20px 40px)")
	for x, want := range map[int]uint8{10: 0, 30: 255, 50: 0, 70: 255, 130: 0, 150: 255, 170: 0, 190: 255} {
		redNear(t, img, x, 50, want, "stripes")
	}

	img = gradientPage(t, "repeating-linear-gradient(to right, #000 20px, #000 40px, #fff 40px, #fff 60px)")
	for x, want := range map[int]uint8{10: 255, 30: 0, 50: 255, 70: 0, 90: 255, 110: 0, 190: 0} {
		redNear(t, img, x, 50, want, "offset stripes, the period's cut on a hard stop")
	}

	img = gradientPage(t, "repeating-linear-gradient(to right, #000, #fff 50px)")
	redNear(t, img, 25, 50, 128, "half way through the first period")
	redNear(t, img, 75, 50, 128, "half way through the second")
	redNear(t, img, 125, 50, 128, "and the third")
	redNear(t, img, 48, 50, 246, "the end of a period")
	redNear(t, img, 52, 50, 10, "the start of the next")

	img = gradientPage(t, "repeating-linear-gradient(to right, #fff 30px, #000 50px)")
	redNear(t, img, 40, 50, 128, "half way through the period as written")
	redNear(t, img, 20, 50, 128, "and through the one before the first stop")
	redNear(t, img, 60, 50, 128, "and the one after the last")
	redNear(t, img, 30, 50, 249, "the first stop's colour where it stands")
	redNear(t, img, 29, 50, 6, "the last stop's just before it")

	img = gradientPage(t, "repeating-radial-gradient(circle at 100px 50px, #000 0 10px, #fff 10px 20px)")
	redNear(t, img, 105, 50, 0, "the first ring")
	redNear(t, img, 115, 50, 255, "the second")
	redNear(t, img, 125, 50, 0, "the third")
	redNear(t, img, 100, 15, 255, "the fourth, upward")

	img = gradientPage(t, "repeating-conic-gradient(from 0deg at 100px 50px, #000 0 25%, #fff 25% 50%)")
	redNear(t, img, 120, 30, 0, "the first sector, up and right")
	redNear(t, img, 120, 70, 255, "the second, down and right")
	redNear(t, img, 80, 70, 0, "the third, down and left")
	redNear(t, img, 80, 30, 255, "the fourth, up and left")
}
