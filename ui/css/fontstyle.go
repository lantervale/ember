package css

import (
	"errors"

	"github.com/lantervale/ember/ui/internal/computed"
)

const (
	kwItalic  = "italic"
	kwOblique = "oblique"
	// obliqueAngle is the slant of oblique given no angle, in degrees.
	obliqueAngle = 14
	// slantLimit is the furthest an oblique slants, either way.
	slantLimit = 90
)

var (
	_ = writes(propFontStyle, fontStyleText, always)
	_ = specifiedForm(propFontStyle, fontStyleForm)
)

var errFontStyle = errors.New("expected normal, italic, or oblique with an angle of -90deg to 90deg or none")

// checkFontStyle is font-style: normal, italic, or oblique with an angle
// or none; a plain angle stays within 90 degrees either way.
func checkFontStyle(v []Component) error {
	given := items(v)
	switch {
	case len(given) == 1 && isWord(given[0], kwNormal, kwItalic, kwOblique):
		return nil
	case len(given) == 2 && isWord(given[0], kwOblique):
		return checkSlant(given[1])
	}

	return errFontStyle
}

// checkSlant is oblique's angle: a math function, or an angle of -90deg
// to 90deg.
func checkSlant(c Component) error {
	d, err := dimOf(c)
	if err != nil || d.Type() != typeAngle {
		return errFontStyle
	}
	if c.Kind == Function {
		return nil
	}
	degrees := d.Resolve(0)
	if degrees < -slantLimit || degrees > slantLimit {
		return errFontStyle
	}

	return nil
}

// slantMoves is how font-style moves: a slant moves and adds by its angle,
// normal standing at 0deg, and italic flips.
func slantMoves() anim {
	return anim{
		kind: interpolated,
		lerp: func(dst, a, b *computed.Computed, t float32) bool {
			from, to, ok := slantAngles(a, b)
			if !ok {
				return false
			}
			setSlant(dst, lerpf(from, to, t))

			return true
		},
		equal: func(a, b *computed.Computed) bool {
			return a.Font.Italic == b.Font.Italic && a.Font.Slant == b.Font.Slant
		},
		add: func(dst, a, b *computed.Computed, _ bool) bool {
			under, over, ok := slantAngles(a, b)
			if !ok {
				return false
			}
			setSlant(dst, under+over)

			return true
		},
	}
}

// slantAngles are the slants of a and b in degrees, when both move: an
// italic end flips.
func slantAngles(a, b *computed.Computed) (float32, float32, bool) {
	if a.Font.Italic && !a.Font.Slant.Oblique || b.Font.Italic && !b.Font.Slant.Oblique {
		return 0, 0, false
	}

	return a.Font.Slant.Angle, b.Font.Slant.Angle, true
}

// setSlant gives dst a slant of angle degrees, within the limit, normal
// at 0.
func setSlant(dst *computed.Computed, angle float32) {
	angle = clampf(angle, -slantLimit, slantLimit)
	if angle == 0 {
		dst.Font.Italic, dst.Font.Slant = false, computed.FontSlant{}
		return
	}
	dst.Font.Italic = true
	dst.Font.Slant = computed.FontSlant{Oblique: true, Angle: angle, Given: true}
}

// fontStyleText is font-style as getComputedStyle writes it.
func fontStyleText(s *computed.Computed) string {
	slant := s.Font.Slant
	switch {
	case !s.Font.Italic:
		return kwNormal
	case !slant.Oblique:
		return kwItalic
	case !slant.Given:
		return kwOblique
	}

	return kwOblique + " " + decimal(slant.Angle) + "deg"
}

// fontStyleForm is a specified font-style as Chrome serializes it: an
// oblique of a plain 0deg is normal, its angle otherwise as given (a math
// function as written, where Chrome folds its constants).
func fontStyleForm(v []Component) string {
	given := items(v)
	if len(given) == 2 && given[1].Kind == Dimension && given[1].Num == 0 {
		return kwNormal
	}

	return specified("", v)
}
