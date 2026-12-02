package css

import (
	"fmt"
	"strings"
)

const fnContrastColor = "contrast-color"

// contrast reads contrast-color(): white or black, whichever contrasts
// more with its colour by WCAG's luminance, white on a tie.
func (p colourParser) contrast(args []Component) (colour, error) {
	toks := items(args)
	if len(toks) != 1 {
		return colour{}, fmt.Errorf("contrast-color() takes one colour")
	}
	col, err := p.read(toks[0], true)
	if err != nil {
		return colour{}, fmt.Errorf("contrast-color(): %w", err)
	}

	lum := luminance(col.sRGB())
	againstWhite := 1.05 / (lum + 0.05)
	againstBlack := (lum + 0.05) / 0.05

	out := colour{sp: spaceSRGB, alpha: 1}
	if againstWhite >= againstBlack {
		out.ch = [3]float64{1, 1, 1}
	}
	return out, nil
}

// luminance is c's relative luminance as WCAG measures it, its channels
// held to sRGB's gamut.
func luminance(c Color) float64 {
	r := srgbToLinear(min(max(c.R, 0), 1))
	g := srgbToLinear(min(max(c.G, 0), 1))
	b := srgbToLinear(min(max(c.B, 0), 1))
	return 0.2126*r + 0.7152*g + 0.0722*b
}

// contrastHex is a contrast-color() as it computes, in hexadecimal; one
// of currentcolor stays as written, as the element's colour is not known
// where computed colours are written.
func contrastHex(c Component) (Component, bool) {
	if c.Kind != Function || !strings.EqualFold(c.Text, fnContrastColor) {
		return Component{}, false
	}
	written := strings.ToLower(c.String())
	if strings.Contains(written, kwCurrentColor) {
		return Component{}, false
	}
	col, err := parseColor(c)
	if err != nil {
		return Component{}, false
	}
	hex := Component{Token: Token{Kind: Hash, Text: hexDigits(col)}}
	return hex, true
}
