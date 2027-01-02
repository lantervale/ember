package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// keywordLonghands are the longhands of the keyword, alignment and word
// families, each with words it takes, which settle late when read through
// variables.
//
//nolint:gochecknoglobals // a test corpus
var keywordLonghands = map[string][]string{
	"-webkit-box-align":            {"start", "center", "baseline"},
	"-webkit-box-pack":             {"start", "justify"},
	"-webkit-font-smoothing":       {"auto", "antialiased", "subpixel-antialiased"},
	"align-content":                {"normal", "space-between", "center", "baseline"},
	"align-items":                  {"normal", "center", "self-start", "baseline"},
	"align-self":                   {"auto", "center", "self-end"},
	"app-region":                   {"none", "drag", "no-drag"},
	"appearance":                   {"none", "auto", "menulist-button"},
	"backface-visibility":          {"visible", "hidden"},
	"box-decoration-break":         {"slice", "clone"},
	"box-sizing":                   {"content-box", "border-box"},
	"break-after":                  {"auto", "avoid", "page", "column"},
	"break-before":                 {"auto", "avoid", "page", "column"},
	"caption-side":                 {"top", "bottom"},
	"column-rule-break":            {"normal", "none", "intersection"},
	"column-rule-style":            {"none", "solid", "dashed"},
	"column-rule-visibility-items": {"normal", "all", "around", "between"},
	"column-wrap":                  {"auto", "nowrap", "wrap"},
	"content-visibility":           {"visible", "hidden", "auto"},
	"direction":                    {"ltr", "rtl"},
	"flex-direction":               {"row", "row-reverse", "column"},
	"font-kerning":                 {"auto", "normal", "none"},
	"font-optical-sizing":          {"auto", "none"},
	"font-synthesis-position":      {"auto", "none"},
	"font-synthesis-small-caps":    {"auto", "none"},
	"font-synthesis-style":         {"auto", "none", "oblique-only"},
	"font-synthesis-weight":        {"auto", "none"},
	"font-variant-caps":            {"normal", "small-caps", "all-petite-caps"},
	"font-variant-emoji":           {"normal", "text", "emoji", "unicode"},
	"hyphens":                      {"none", "manual", "auto"},
	"image-orientation":            {"from-image", "none"},
	"image-rendering":              {"auto", "pixelated"},
	"interpolate-size":             {"numeric-only", "allow-keywords"},
	"isolation":                    {"auto", "isolate"},
	"justify-items":                {"legacy", "center", "left"},
	"justify-self":                 {"auto", "right", "self-start"},
	"line-break":                   {"auto", "loose", "anywhere"},
	"mask-border-mode":             {"alpha", "luminance"},
	"mix-blend-mode":               {"normal", "multiply", "plus-lighter"},
	"object-fit":                   {"fill", "contain", "scale-down"},
	"outline-style":                {"none", "auto", "dotted"},
	"overflow-wrap":                {"normal", "break-word", "anywhere"},
	"overflow-x":                   {"visible", "hidden", "scroll"},
	"overflow-y":                   {"visible", "clip", "auto"},
	"overscroll-behavior-x":        {"auto", "contain", "none"},
	"overscroll-behavior-y":        {"auto", "contain", "none"},
	"position":                     {"static", "relative", "absolute", "sticky"},
	"resize":                       {"none", "both", "horizontal", "block"},
	"row-rule-break":               {"normal", "none", "intersection"},
	"row-rule-style":               {"none", "solid", "double"},
	"row-rule-visibility-items":    {"normal", "all", "around"},
	"ruby-align":                   {"space-around", "space-between", "center", "start"},
	"ruby-position":                {"over", "under"},
	"table-layout":                 {"auto", "fixed"},
	"text-align":                   {"start", "center", "justify", "-webkit-center"},
	"text-autospace":               {"normal", "no-autospace"},
	"text-box-trim":                {"none", "trim-start", "trim-both"},
	"text-combine-upright":         {"none", "all"},
	"text-decoration-skip-ink":     {"auto", "none", "all"},
	"text-decoration-style":        {"solid", "wavy", "dotted"},
	"text-orientation":             {"mixed", "upright", "sideways"},
	"text-rendering":               {"auto", "optimizespeed", "geometricprecision"},
	"text-spacing-trim":            {"normal", "space-all", "trim-start"},
	"text-wrap-style":              {"auto", "balance", "pretty"},
	"unicode-bidi":                 {"normal", "embed", "isolate-override"},
	"word-break":                   {"normal", "break-all", "keep-all"},
	"writing-mode":                 {"horizontal-tb", "vertical-rl", "vertical-lr"},
}

// Every keyword longhand read through variables settles late; a plain word
// is not late.
func TestAKeywordLonghandReadThroughVariablesIsLateAtParse(t *testing.T) {
	t.Parallel()

	for name, words := range keywordLonghands {
		require.NotNil(t, languageProps[name].late, name)
		d := declaration(t, name+": var(--k)")
		assert.NotNil(t, d.Late(), name)
		_, read := d.Specified()
		assert.False(t, read, name)
		plain := declaration(t, name+": "+words[0])
		assert.Nil(t, plain.Late(), "%s: %s", name, words[0])
	}
}

// Settling a keyword late computes what the token path computed: the same
// sheet, once as parsed and once with its late values taken away so the
// element substitutes the tokens, gives one style for every word of the
// longhand, the keywords of the cascade, a value it refuses and none, under a
// parent that sets the longhand's first word.
func TestALateKeywordComputesAsSubstitutingDid(t *testing.T) {
	t.Parallel()

	for name, words := range keywordLonghands {
		values := append([]string{"inherit", "initial", "unset", "nope", "12px", ""}, words...)
		for _, value := range values {
			sheet := "div { " + name + ": " + words[len(words)-1] + " } .p { --k: " + value + "; " + name + ": var(--k) }"
			late := plainStyleUnder(t, sheet, false)
			tokens := plainStyleUnder(t, sheet, true)

			assert.Equal(t, tokens, late, "%s through a variable holding %q", name, value)
		}
	}
}
