package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func computedHyphenation(t *testing.T, sheet, property string) string {
	t.Helper()
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, property)

	return value
}

func TestHyphenationComputesAsChromeWritesIt(t *testing.T) {
	for _, c := range []struct{ property, declared, want string }{
		{"hyphens", "auto", "auto"},
		{"hyphenate-character", `"="`, `"="`},
		{"hyphenate-character", "auto", "auto"},
		{"hyphenate-limit-chars", "auto auto auto", "auto"},
		{"hyphenate-limit-chars", "5 2 calc(3.1)", "5 2 3"},
		{"hyphenate-limit-chars", "auto 2 2", "auto 2"},
		{"hyphenate-limit-chars", "auto 2 auto", "auto 2 auto"},
		{"hyphenate-limit-chars", "1 2 3 4", "auto"},
		{"hyphenate-limit-lines", "calc(4.1)", "4"},
		{"hyphenate-limit-lines", "-1", "no-limit"},
	} {
		sheet := "div { " + c.property + ": " + c.declared + " }"

		got := computedHyphenation(t, sheet, c.property)

		assert.Equal(t, c.want, got, c.property+": "+c.declared)
	}
}

func TestHyphenationLimitsInterpolateAsIntegers(t *testing.T) {
	chars := "@keyframes chars { from { hyphenate-limit-chars: 5 1 2 } to { hyphenate-limit-chars: 17 5 10 } }\n" +
		"div { animation: chars 100s linear -25s }"
	single := "@keyframes one { from { hyphenate-limit-chars: 5 } to { hyphenate-limit-chars: 17 } }\n" +
		"div { animation: one 100s linear -25s }"
	lines := "@keyframes lines { from { hyphenate-limit-lines: 10 } to { hyphenate-limit-lines: 20 } }\n" +
		"div { animation: lines 100s linear -30s }"

	assert.Equal(t, "8 2 4", computedHyphenation(t, chars, "hyphenate-limit-chars"))
	assert.Equal(t, "8", computedHyphenation(t, single, "hyphenate-limit-chars"))
	assert.Equal(t, "13", computedHyphenation(t, lines, "hyphenate-limit-lines"))
}

func TestAFlippedHyphenationIsWrittenAsItShows(t *testing.T) {
	for _, c := range []struct{ property, to, before, after string }{
		{"hyphens", "auto", "manual", "auto"},
		{"hyphenate-character", `"e"`, "auto", `"e"`},
		{"hyphenate-limit-chars", "10", "auto", "10"},
		{"hyphenate-limit-lines", "4", "no-limit", "4"},
	} {
		keyframes := "@keyframes flips { from { " + c.property + ": initial } to { " + c.property + ": " + c.to + " } }\n"
		early := keyframes + "div { animation: flips 100s linear -30s }"
		late := keyframes + "div { animation: flips 100s linear -60s }"

		assert.Equal(t, c.before, computedHyphenation(t, early, c.property), c.property)
		assert.Equal(t, c.after, computedHyphenation(t, late, c.property), c.property)
	}
}

func TestHyphenationIsTheInitialOneWhereNothingIsDeclared(t *testing.T) {
	assert.Equal(t, "manual", computedHyphenation(t, "", "hyphens"))
	assert.Equal(t, "auto", computedHyphenation(t, "", "hyphenate-character"))
	assert.Equal(t, "auto", computedHyphenation(t, "", "hyphenate-limit-chars"))
	assert.Equal(t, "no-limit", computedHyphenation(t, "", "hyphenate-limit-lines"))
}

func TestHyphenateLimitLinesIsInherited(t *testing.T) {
	sheet := "body { hyphenate-limit-lines: 30 }"

	got := computedHyphenation(t, sheet, "hyphenate-limit-lines")

	assert.Equal(t, "30", got)
}
