package css

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/values"
)

const (
	propFontPalette = "font-palette"
	fnPaletteMix    = "palette-mix"
	nameXYZD65      = "xyz-d65"
)

var (
	_ = specifiedForm(propFontPalette, fontPaletteForm)
	_ = writes(propFontPalette, fontPaletteText, always)
)

// paletteMix is a palette-mix(): the colour space its palettes mix in,
// "" for oklab, the hue interpolation of a polar one, "" for shorter,
// and the palettes with their shares.
type paletteMix struct {
	space  string
	hue    string
	shares []paletteShare
}

// paletteShare is one palette of a palette-mix(): its name or the text
// of the mix it is, its percentage when given, and that percentage as
// written when a math function gave it.
type paletteShare struct {
	palette string
	percent float64
	given   bool
	written string
}

// readPaletteMix reads a palette-mix() as color-mix() is read: an
// interpolation method or none, then one palette or more, each with a
// percentage of 0% to 100% or none.
func readPaletteMix(c Component) (paletteMix, error) {
	parts := splitOn(c.Args, func(c Component) bool { return c.Kind == Comma })
	var mix paletteMix
	head := items(parts[0])
	if len(head) > 0 && isWord(head[0], "in") {
		if _, _, err := mixMethod(head); err != nil {
			return paletteMix{}, err
		}
		mix.space, mix.hue = mixSpaceNames(head)
		parts = parts[1:]
	}
	if len(parts) == 0 {
		return paletteMix{}, errors.New("palette-mix() takes one palette or more")
	}
	for _, part := range parts {
		share, err := readPaletteShare(items(part))
		if err != nil {
			return paletteMix{}, err
		}
		mix.shares = append(mix.shares, share)
	}

	return mix, nil
}

// mixSpaceNames are the colour space and hue interpolation of an
// interpolation method as their canonical names: oklab and shorter,
// the defaults, as "".
func mixSpaceNames(head []Component) (string, string) {
	space := strings.ToLower(head[1].Text)
	switch space {
	case "oklab":
		space = ""
	case "xyz":
		space = nameXYZD65
	}
	hue := ""
	if len(head) == 4 {
		hue = strings.ToLower(head[2].Text)
	}
	if hue == hueMethods[0] {
		hue = ""
	}

	return space, hue
}

// readPaletteShare reads one palette of a palette-mix() and its
// percentage, before or after it.
func readPaletteShare(toks []Component) (paletteShare, error) {
	var share paletteShare
	switch len(toks) {
	case 1:
	case 2:
		if isPercentage(toks[0]) {
			toks[0], toks[1] = toks[1], toks[0]
		}
		percent, err := mixPercent(toks[1])
		if err != nil {
			return paletteShare{}, err
		}
		share.percent, share.given = percent, true
		if toks[1].Kind == Function {
			share.written = toks[1].String()
		}
	default:
		return paletteShare{}, fmt.Errorf("expected a palette and a percentage, found %q", join(toks))
	}
	palette, err := paletteName(toks[0])
	if err != nil {
		return paletteShare{}, err
	}
	share.palette = palette

	return share, nil
}

// paletteName is a palette of palette-mix() as it computes: normal,
// light or dark in lower case, a --name as written, a palette-mix() as
// its computed text.
func paletteName(c Component) (string, error) {
	switch {
	case c.Kind == Function && strings.EqualFold(c.Text, fnPaletteMix):
		mix, err := readPaletteMix(c)
		if err != nil {
			return "", err
		}
		return mix.text(true), nil
	case c.Kind == Ident && strings.HasPrefix(c.Text, "--"):
		return c.Text, nil
	case isWord(c, kwNormal, "light", "dark"):
		return strings.ToLower(c.Text), nil
	}

	return "", fmt.Errorf("expected normal, light, dark, a --name or a palette-mix(), found %q", c.String())
}

// text is the palette-mix() as Chrome writes it, its math functions
// resolved when computed. The percentages are written whole unless none
// was given, or they share 100% evenly; a lone palette's 100% is unsaid.
func (m paletteMix) text(computed bool) string {
	var parts []string
	if m.space != "" {
		method := "in " + m.space
		if m.hue != "" {
			method += " " + m.hue + " hue"
		}
		parts = append(parts, method)
	}
	percents := m.percents(computed)
	for i, share := range m.shares {
		part := share.palette
		if percents[i] != "" {
			part += " " + percents[i]
		}
		parts = append(parts, part)
	}

	return fnPaletteMix + "(" + strings.Join(parts, ", ") + ")"
}

// percents are the shares' percentages as written, "" for an unsaid one.
func (m paletteMix) percents(computed bool) []string {
	out := make([]string, len(m.shares))
	pcts := make([]float64, len(m.shares))
	given := make([]bool, len(m.shares))
	anyGiven, anyWritten := false, false
	for i, share := range m.shares {
		pcts[i], given[i] = share.percent, share.given
		anyGiven = anyGiven || share.given
		anyWritten = anyWritten || share.written != ""
	}

	if !computed && anyWritten {
		for i, share := range m.shares {
			out[i] = m.givenText(share)
		}
		return out
	}
	if !anyGiven {
		return out
	}
	filled := values.MixPercents(pcts, given)
	if evenHundred(filled) {
		return out
	}
	for i, pct := range filled {
		out[i] = decimal(float32(pct)) + "%"
	}

	return out
}

// givenText is a share's percentage as written in a specified value.
func (paletteMix) givenText(share paletteShare) string {
	switch {
	case share.written != "":
		return share.written
	case share.given:
		return decimal(float32(share.percent)) + "%"
	}

	return ""
}

// evenHundred reports percentages that share 100% evenly.
func evenHundred(pcts []float64) bool {
	sum := 0.0
	for _, pct := range pcts {
		if float32(pct) != float32(pcts[0]) {
			return false
		}
		sum += pct
	}

	return float32(sum) == 100
}

// checkPalette is a font-palette value: normal, light, dark, a --name or
// a palette-mix().
func checkPalette(c Component) error {
	_, err := paletteName(c)

	return err
}

// paletteOf is font-palette's computed value: "" for normal.
func paletteOf(_ *ctx, v []Component) string {
	palette, _ := paletteName(v[0])
	if palette == kwNormal {
		return ""
	}

	return palette
}

// fontPaletteForm is a specified font-palette as Chrome serializes it:
// a palette-mix() with its interpolation method and percentages in
// their canonical form.
func fontPaletteForm(v []Component) string {
	given := items(v)
	if len(given) == 1 && given[0].Kind == Function && strings.EqualFold(given[0].Text, fnPaletteMix) {
		mix, err := readPaletteMix(given[0])
		if err == nil {
			return mix.text(false)
		}
	}

	return specified("", v)
}

// fontPaletteText is font-palette as getComputedStyle writes it.
func fontPaletteText(s *computed.Computed) string {
	if s.Font.Palette == "" {
		return kwNormal
	}

	return s.Font.Palette
}

// palettesMoving moves one palette into another through a palette-mix()
// of the two in oklab; past either end it is that end's palette.
//
//nolint:gochecknoglobals // an interpolation, fixed
var palettesMoving = interp[string]{
	lerp: func(a, b string, t float32) (string, bool) {
		switch {
		case t <= 0:
			return a, true
		case t >= 1:
			return b, true
		}
		toB := roundPercent(float64(t) * 100)
		mix := paletteMix{shares: []paletteShare{
			{palette: paletteWord(a), percent: 100 - toB, given: true},
			{palette: paletteWord(b), percent: toB, given: true},
		}}

		return mix.text(true), true
	},
	equal: same[string],
}

// roundPercent is a percentage to the thousandth, the float32 noise of
// a progress taken off.
func roundPercent(pct float64) float64 {
	return math.Round(pct*1000) / 1000
}

// paletteWord is a computed palette as palette-mix() names it.
func paletteWord(palette string) string {
	if palette == "" {
		return kwNormal
	}

	return palette
}
