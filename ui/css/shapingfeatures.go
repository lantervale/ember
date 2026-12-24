//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

// variantFeatures are the OpenType features each keyword of
// font-variant's longhands turns on, or off for the features after a
// minus, as Chrome asks HarfBuzz for them.
//
//nolint:gochecknoglobals // a lookup table
var variantFeatures = map[string]string{
	computed.WordNone:            "-liga,-clig,-dlig,-hlig,-calt",
	"common-ligatures":           "liga,clig",
	"no-common-ligatures":        "-liga,-clig",
	"discretionary-ligatures":    "dlig",
	"no-discretionary-ligatures": "-dlig",
	"historical-ligatures":       "hlig",
	"no-historical-ligatures":    "-hlig",
	"contextual":                 "calt",
	"no-contextual":              "-calt",
	"lining-nums":                "lnum",
	"oldstyle-nums":              "onum",
	"proportional-nums":          "pnum",
	"tabular-nums":               "tnum",
	"diagonal-fractions":         "frac",
	"stacked-fractions":          "afrc",
	"ordinal":                    "ordn",
	"slashed-zero":               "zero",
	"jis78":                      "jp78",
	"jis83":                      "jp83",
	"jis90":                      "jp90",
	"jis04":                      "jp04",
	"simplified":                 "smpl",
	"traditional":                "trad",
	"full-width":                 "fwid",
	"proportional-width":         "pwid",
	computed.WordRuby:            computed.WordRuby,
	"historical-forms":           "hist",
	computed.WordSuper:           "sups",
	computed.WordSub:             "subs",
}

// shapingFeatures are the features t's text is shaped with, HarfBuzz's
// way: the common ligatures and contextual alternates text-rendering:
// optimizeSpeed turns off where font-variant-ligatures names neither,
// font-variant's longhands but its capitals, then
// font-kerning, then the optional ligatures letter-spacing turns off,
// then, after a '|' where a face's @font-face features go
// (shape.Splice), font-feature-settings, a later one overriding an
// earlier, and font-variant-position last, which Chrome's settings do not
// turn off.
func shapingFeatures(t *computed.Text) string {
	var out, settings []string
	if t.TextRendering == computed.OptimizeSpeed {
		lig := " " + t.FontVariant.Ligatures + " "
		if !strings.Contains(lig, "common-ligatures ") && lig != " none " {
			out = append(out, variantFeatures["no-common-ligatures"])
		}
		if !strings.Contains(lig, "contextual ") && lig != " none " {
			out = append(out, variantFeatures["no-contextual"])
		}
	}
	for _, v := range []string{t.FontVariant.Ligatures, t.FontVariant.Numeric, t.FontVariant.EastAsian,
		t.FontVariant.Alternates} {
		for _, w := range strings.Fields(v) {
			if f := variantFeatures[w]; f != "" {
				out = append(out, f)
			}
		}
	}
	switch t.Kerning {
	case computed.KerningNone:
		out = append(out, "-kern")
	case computed.KerningNormal:
		out = append(out, "kern")
	case computed.KerningAuto:
	}
	if t.LetterSpacing != (computed.Spacing{}) {
		out = append(out, variantFeatures[computed.WordNone])
	}
	for part := range strings.SplitSeq(t.FeatureSettings, ", ") {
		tag, value, _ := strings.Cut(part, " ")
		tag = strings.Trim(tag, `"`)
		switch {
		case tag == "":
		case value == "":
			settings = append(settings, tag)
		case value == "0":
			settings = append(settings, "-"+tag)
		default:
			settings = append(settings, tag+"="+value)
		}
	}
	if f := variantFeatures[t.FontVariant.Position]; f != "" {
		settings = append(settings, f)
	}
	if len(out) == 0 {
		return strings.Join(settings, ",")
	}
	return strings.Join(out, ",") + "|" + strings.Join(settings, ",")
}
