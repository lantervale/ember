//go:build chrome && gpu

package ui_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

// TestPagesLookLikeChrome compares pages drawn by ember with Chrome's
// screenshots of the same pages, pixel by pixel. Run with
// -tags 'chrome gpu'; EMBER_UI_REPORTS keeps the reports in a folder. The
// thresholds are today's differences, lowered as text rendering and the
// controls' looks close in on Chrome's.
func TestPagesLookLikeChrome(t *testing.T) {
	for _, c := range []struct {
		pkg  string
		w, h int
		mean float64
	}{
		{"./internal/pages/states", 520, 80, 0.004},
		{"./internal/pages/m0", 800, 600, 0.0002},
		{"./internal/pages/mocka", 520, 720, 0.002},
		{"./internal/pages/glyphs", 400, 320, 0.0029},
		{"./internal/pages/corners", 360, 270, 0.0003},
		{"./internal/pages/dashes", 300, 520, 0.001},
		{"./internal/pages/insets", 420, 500, 0.0012},
		{"./internal/pages/radii", 520, 190, 0.0003},
		{"./internal/pages/shadows", 420, 280, 0.008},
		{"./internal/pages/markers", 400, 330, 0.0056},
		{"./internal/pages/pixelated", 420, 130, 0.0002},
		{"./internal/pages/scrolled", 300, 320, 0.008},
		{"./internal/pages/scrollbar-parts", 480, 230, 0.0003},
		{"./internal/pages/scrollbar-gutter", 560, 210, 0.0015},
		{"./internal/pages/scrollbar-buttons", 560, 250, 0.0004},
		{"./internal/pages/scrollbar-viewport", 320, 260, 0.0004},
		{"./internal/pages/scrollbar-resizer", 480, 160, 0.0006},
		{"./internal/pages/textarea-resizer", 420, 170, 0.003},
		{"./internal/pages/scrollbar-fields", 480, 230, 0.003},
		{"./internal/pages/control-parts", 440, 280, 0.001},
		{"./internal/pages/control-generated", 420, 280, 0.003},
		{"./internal/pages/control-states", 440, 240, 0.001},
		{"./internal/pages/clamped-line-ends", 740, 240, 0.0045},
		{"./internal/pages/viewport-top", 320, 260, 0.0037},
		{"./internal/pages/viewport-end", 320, 260, 0.0038},
		{"./internal/pages/top-layer", 320, 240, 0.002},
		{"./internal/pages/top-layer-blends", 400, 180, 0.0006},
		{"./internal/pages/translated", 300, 200, 0.006},
		{"./internal/pages/tooltip-placed", 320, 200, 0.005},
		{"./internal/pages/details-closed", 240, 120, 0.006},
		{"./internal/pages/canvas", 520, 300, 0.0005},
		{"./internal/pages/iframe", 600, 200, 0.003},
		{"./internal/pages/iframe-borders", 560, 140, 0.0001},
		{"./internal/pages/iframe-faded", 640, 140, 0.001},
		{"./internal/pages/nine-patch", 360, 160, 0.0003},
		{"./internal/pages/border-image-only", 320, 100, 0.0002},
		{"./internal/pages/border-repeat", 420, 130, 0.0017},
		{"./internal/pages/border-image-width", 460, 170, 0.0007},
		{"./internal/pages/flex-negative-margin", 640, 220, 0.0004},
		{"./internal/pages/img-crisp", 160, 104, 0.0002},
		{"./internal/pages/img-crisp-animated", 176, 120, 0.004},
		{"./internal/pages/bevels", 480, 120, 0.0001},
		{"./internal/pages/mitres", 560, 90, 0.0002},
		{"./internal/pages/disabled", 480, 110, 0.0024},
		{"./internal/pages/gradients", 520, 376, 0.0009},
		{"./internal/pages/conic", 360, 180, 0.0009},
		{"./internal/pages/radial", 440, 216, 0.0007},
		{"./internal/pages/pixel-crisp", 160, 104, 0.0013},
		{"./internal/pages/field-case", 420, 200, 0.0035},
		{"./internal/pages/broken-image", 420, 280, 0.008},
		{"./internal/pages/rowspan-rows", 460, 160, 0.0002},
		{"./internal/pages/rounded-clip", 560, 330, 0.0028},
		{"./internal/pages/table-caption", 420, 160, 0.003},
		{"./internal/pages/table-model", 640, 360, 0.0025},
		{"./internal/pages/background-boxes", 640, 330, 0.0018},
		{"./internal/pages/debug-grid", 640, 180, 0.004},
		{"./internal/pages/decorations", 420, 560, 0.007},
		{"./internal/pages/decoration-caps", 440, 420, 0.0095},
		{"./internal/pages/underline-position", 560, 450, 0.009},
		{"./internal/pages/word-spacing", 420, 440, 0.0065},
		{"./internal/pages/text-properties", 420, 490, 0.0086},
		{"./internal/pages/vertical-align", 420, 620, 0.0032},
		{"./internal/pages/font-smoothing", 420, 520, 0.0018},
		{"./internal/pages/background-size", 660, 330, 0.0011},
		{"./internal/pages/background-layers", 640, 330, 0.003},
		{"./internal/pages/clip-path", 680, 470, 0.0015},
		{"./internal/pages/individual-transforms", 600, 420, 0.0004},
		{"./internal/pages/transformed-gradients", 640, 560, 0.0025},
		{"./internal/pages/slanted-edges", 660, 380, 0.0012},
		{"./internal/pages/filters", 600, 420, 0.003},
		{"./internal/pages/masks", 680, 560, 0.0009},
		{"./internal/pages/blend-modes", 600, 330, 0.0015},
		{"./internal/pages/plus-lighter", 420, 180, 0.0006},
		{"./internal/pages/mask-composite", 460, 260, 0.0004},
		{"./internal/pages/webkit-masks", 380, 180, 0.001},
		{"./internal/pages/backdrop-filter", 560, 360, 0.001},
		{"./internal/pages/url-filters", 500, 410, 0.0045},
		{"./internal/pages/background-blend", 600, 260, 0.0012},
		{"./internal/pages/svg-pictures", 860, 640, 0.0008},
		{"./internal/pages/picture-corners", 440, 360, 0.0015},
		{"./internal/pages/svg-percentages", 880, 460, 0.0008},
		{"./internal/pages/svg-ink", 420, 130, 0.0008},
		{"./internal/pages/svg-tree", 320, 200, 0.0015},
		{"./internal/pages/svg-large", 420, 300, 0.0015},
		{"./internal/pages/svg-shapes", 480, 130, 0.0008},
		{"./internal/pages/svg-strokes", 500, 240, 0.0013},
		{"./internal/pages/multicol", 640, 440, 0.0046},
		{"./internal/pages/column-span", 640, 420, 0.004},
		{"./internal/pages/column-cuts", 560, 420, 0.0025},
		{"./internal/pages/column-cuts-more", 560, 420, 0.0035},
		{"./internal/pages/column-lanes-more", 560, 420, 0.0035},
		{"./internal/pages/inline-opacity", 420, 290, 0.002},
		{"./internal/pages/held-blend", 320, 220, 0.0005},
		{"./internal/pages/table-collapse", 520, 240, 0.0022},
		{"./internal/pages/generated", 640, 440, 0.0025},
		{"./internal/pages/optgroups", 520, 100, 0.016},
		{"./internal/pages/listboxes", 520, 140, 0.0035},
		{"./internal/pages/selection", 560, 560, 0.004},
		{"./internal/pages/selection-marks", 420, 560, 0.0035},
		{"./internal/pages/field-selection", 320, 60, 0.004},
		{"./internal/pages/ico-bmp", 492, 264, 0.0002},
		{"./internal/pages/math-functions", 520, 330, 0.0006},
		{"./internal/pages/color-scheme", 560, 160, 0.0018},
		{"./internal/pages/doubles", 560, 230, 0.0003},
		{"./internal/pages/collapsed-styles", 520, 160, 0.0001},
		{"./internal/pages/rounded-colours", 480, 90, 0.0005},
		{"./internal/pages/collapsed-joins", 600, 220, 0.0001},
		{"./internal/pages/rounded-styles", 520, 150, 0.001},
		{"./internal/pages/rounded-scaled", 520, 210, 0.0023},
		{"./internal/pages/text-uneven", 460, 300, 0.0095},
		{"./internal/pages/transformed-on-a-pixel", 1200, 220, 0.0085},
		{"./internal/pages/rounded-dashes", 560, 160, 0.0012},
		{"./internal/pages/outline-styles", 520, 160, 0.001},
		{"./internal/pages/direction", 400, 400, 0.003},
		{"./internal/pages/direction-more", 400, 420, 0.003},
		{"./internal/pages/lists", 520, 300, 0.0032},
		{"./internal/pages/list-inside", 520, 360, 0.0072},
		{"./internal/pages/list-counters", 440, 300, 0.0042},
		{"./internal/pages/first-letter-line", 560, 420, 0.0058},
		{"./internal/pages/initial-letter", 520, 260, 0.008},
		{"./internal/pages/initial-letter-vertical", 520, 260, 0.0095},
		{"./internal/pages/first-line-more", 560, 420, 0.0042},
		{"./internal/pages/floats-in-lines", 560, 420, 0.0062},
		{"./internal/pages/font-synthesis", 520, 300, 0.007},
		{"./internal/pages/text-stroke", 480, 420, 0.0095},
		{"./internal/pages/marker-properties", 420, 360, 0.0025},
		{"./internal/pages/opentype", 440, 360, 0.0095},
		{"./internal/pages/background-text", 640, 300, 0.0031},
		{"./internal/pages/border-image-gradient", 420, 176, 0.001},
		{"./internal/pages/text-sizes", 420, 240, 0.008},
		{"./internal/pages/text-baselines", 300, 440, 0.012},
		{"./internal/pages/font-variations", 520, 320, 0.0065},
		{"./internal/pages/variable-layout", 480, 280, 0.01},
		{"./internal/pages/colour-fonts", 520, 340, 0.0025},
		{"./internal/pages/joined", 440, 520, 0.0055},
		{"./internal/pages/syllables", 420, 400, 0.0058},
		{"./internal/pages/scripts", 420, 400, 0.0045},
		{"./internal/pages/han-spacing", 560, 480, 0.0055},
		{"./internal/pages/line-break", 480, 420, 0.0075},
		{"./internal/pages/ascii-breaks", 520, 440, 0.01},
		{"./internal/pages/shaped-whole", 460, 480, 0.0052},
		{"./internal/pages/shaped-whole-rtl", 460, 480, 0.0038},
		{"./internal/pages/writing-modes", 480, 240, 0.0075},
		{"./internal/pages/positioned-pictures", 560, 260, 0.0005},
		{"./internal/pages/break-spaces", 420, 520, 0.0035},
		{"./internal/pages/vertical-glyphs", 420, 240, 0.0075},
		{"./internal/pages/vertical-selection", 420, 240, 0.0045},
		{"./internal/pages/vertical-selection-marks", 520, 240, 0.003},
		{"./internal/pages/vertical-root", 400, 240, 0.004},
	} {
		t.Run(c.pkg, func(t *testing.T) {
			uichrome.Shard(t)
			if why := unlikePinned(c.pkg); why != "" {
				uichrome.UnlikePinned(t, why)
			}
			if c.pkg == "./internal/pages/img-crisp-animated" {
				uichrome.WithinAnimated(t, c.pkg, c.w, c.h, c.mean)
				return
			}
			uichrome.Within(t, c.pkg, c.w, c.h, c.mean)
		})
	}
}

// unlikePinned is how the pinned Chrome for Testing draws a page unlike
// the stable Chrome ui follows (158.0.8127.37 on a Mac); empty for a page
// both draw alike.
func unlikePinned(pkg string) string {
	switch pkg {
	case "./internal/pages/scrollbar-gutter":
		return "scrollbar-color's bars take room, and a short styled thumb is shorter than 26 points"
	case "./internal/pages/scrollbar-buttons", "./internal/pages/scrollbar-resizer":
		return "a short styled thumb is shorter than 26 points"
	case "./internal/pages/ico-bmp":
		return "ICO and BMP pictures are drawn otherwise"
	}
	return ""
}

// TestFlaggedPagesLookLikeChrome is TestPagesLookLikeChrome for pages of
// what Chrome ships behind a flag, turned on.
func TestFlaggedPagesLookLikeChrome(t *testing.T) {
	for _, c := range []struct {
		pkg     string
		w, h    int
		mean    float64
		feature string
	}{
		{"./internal/pages/line-clamp-past", 420, 360, 0.003, "CSSLineClamp"},
		{"./internal/pages/line-clamp-floats", 720, 400, 0.003, "CSSLineClamp"},
	} {
		t.Run(c.pkg, func(t *testing.T) {
			uichrome.WithinWith(t, c.pkg, c.w, c.h, c.mean, c.feature)
		})
	}
}

func TestZoomedPagesLookLikeChrome(t *testing.T) {
	for _, c := range []struct {
		pkg  string
		w, h int
		zoom float32
		mean float64
	}{
		{"./internal/pages/zoom-snap", 232 * 3, 101 * 3, 3, 0.0002},
		{"./internal/pages/img-zoomed", 240, 156, 1.5, 0.0002},
		{"./internal/pages/img-zoomed", 400, 260, 2.5, 0.0002},
		{"./internal/pages/glyphs", 300, 240, 0.75, 0.0035},
	} {
		t.Run(c.pkg, func(t *testing.T) {
			uichrome.WithinZoomed(t, c.pkg, c.w, c.h, c.zoom, c.mean)
		})
	}
}

// TestClassicBarsLookLikeChromes holds boxes whose bars have no
// scrollbar-color to Chrome's own classic bars, light and dark (ember#812),
// and to the parts a page of them asks every Chrome to draw alike.
func TestClassicBarsLookLikeChromes(t *testing.T) {
	t.Run("own", func(t *testing.T) {
		uichrome.WithinClassicBars(t, "./internal/pages/classic-scrollbars", 680, 260, 0.001)
	})
	t.Run("parts", func(t *testing.T) {
		uichrome.Within(t, "./internal/pages/classic-scrollbars", 680, 260, 0.001)
	})
}
