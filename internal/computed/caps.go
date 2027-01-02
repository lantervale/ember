package computed

import (
	"math"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"
)

// smallCapsScale is the size of a synthesised small capital to the
// font's, Chrome's kSmallCapsFontSizeMultiplier.
const smallCapsScale = 0.7

// CapsRun is a part of a text drawn in one font where small capitals are
// synthesised.
type CapsRun struct {
	Text string
	Font Font
	// Lower is a run of letters written in lowercase, shaped apart from what stands beside it
	// whatever font that is drawn in.
	Lower bool
}

// SmallCaps splits text into the runs f's font-variant-caps draws it in,
// as Chrome synthesises small capitals for a face that has none: what it
// makes small capitals uppercased at 70% of the size rounded to a whole
// one, the rest as they are, each run's font without Caps. A run ends where
// the case of the letters changes, even between two of one size. It is nil
// where f synthesises none, font-synthesis leaving out small-caps.
func (f Font) SmallCaps(text string) []CapsRun {
	if !f.Caps.synthesised() || f.Synthesis&NoSyntheticSmallCaps != 0 {
		return nil
	}
	plain := f
	plain.Caps = NormalCaps
	small := plain
	// Chrome makes the scaled face at a whole size (SimpleFontData::CreateScaledFontData).
	small.Size = float32(math.Round(float64(f.Size * smallCapsScale)))
	byFeatures := f.Caps == UnicaseFeatures
	if byFeatures {
		small = plain
		small.Features = "smcp,c2sc"
		if f.Features != "" {
			small.Features += "," + f.Features
		}
	}

	var out []CapsRun
	start, lower := 0, false
	flush := func(end int) {
		if end == start {
			return
		}

		run := CapsRun{Text: text[start:end], Font: plain, Lower: lower}
		if f.Caps.smallens(lower) {
			run.Font = small
			if !byFeatures {
				run.Text = upper.String(run.Text)
			}
		}
		out = append(out, run)
		start = end
	}
	for i, r := range text {
		now := unicode.IsLower(r)
		if now != lower && !combines(text[i:]) {
			flush(i)
			lower = now
		}
	}
	flush(len(text))

	return out
}

// combines reports whether text starts with a mark of the letter before it, which goes with the
// case of that one, as in Chrome.
func combines(text string) bool { return norm.NFD.PropertiesString(text).CCC() != 0 }

func (c FontCaps) synthesised() bool { return c != NormalCaps && c != TitlingCaps }

// upper uppercases a small capitals' run as Chrome does, ß as SS.
var upper = cases.Upper(language.Und) //nolint:gochecknoglobals // a Caser built once

// smallens reports whether c draws a lowercase letter, or what is none, as
// a small capital: the first alone, both for the all- values, the second
// alone for unicase, as Chrome draws them.
func (c FontCaps) smallens(lower bool) bool {
	switch c {
	case SmallCaps, PetiteCaps:
		return lower
	case AllSmallCaps, AllPetiteCaps:
		return true
	case Unicase, UnicaseFeatures:
		return !lower
	case NormalCaps, TitlingCaps:
	}

	return false
}
