package css

import (
	"errors"

	"github.com/lantervale/ember/internal/computed"
)

const (
	kwItalic  = "italic"
	kwOblique = "oblique"
)

var (
	_ = writes(computed.PropFontStyle, fontStyleText, always)
	_ = specifiedForm(computed.PropFontStyle, fontStyleForm)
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
	if degrees < -computed.SlantLimit || degrees > computed.SlantLimit {
		return errFontStyle
	}

	return nil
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
