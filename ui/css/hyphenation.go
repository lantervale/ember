package css

import (
	"errors"
	"math"
	"strconv"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

const (
	propHyphens            = "hyphens"
	propRubyPosition       = "ruby-position"
	propHyphenateCharacter = "hyphenate-character"
	propHyphenateChars     = "hyphenate-limit-chars"
	propHyphenateLines     = "hyphenate-limit-lines"
	kwNoLimit              = "no-limit"
)

var (
	_ = writes(propHyphens, func(s *computed.Computed) string { return s.Hyphenation.Hyphens }, always)
	_ = writes(propHyphenateCharacter, func(s *computed.Computed) string { return s.Hyphenation.Character }, always)
	_ = writes(propHyphenateChars, hyphenCharsText, always)
	_ = writes(propHyphenateLines, hyphenLinesText, always)
)

var errHyphenChars = errors.New("expected one to three of auto or an integer of 1 or more")

//nolint:gochecknoglobals // a term, fixed
var nonNegativeInteger = term(func(c Component) error {
	if err := wholeNumber(c); err != nil {
		return err
	}
	if c.Kind == Number && c.Num < 0 {
		return errors.New("expected an integer of 0 or more")
	}

	return nil
})

// checkHyphenateChars takes one to three of auto or a positive integer.
func checkHyphenateChars(v []Component) error {
	if len(v) < 1 || len(v) > 3 {
		return errHyphenChars
	}
	for _, c := range v {
		if isWord(c, kwAuto) {
			continue
		}
		if err := wholeNumber(c); err != nil {
			return errHyphenChars
		}
	}

	return nil
}

// hyphensOf is hyphens' computed value: its keyword.
func hyphensOf(_ *ctx, v []Component) string {
	return strings.ToLower(v[0].Text)
}

// hyphenCharacterOf is hyphenate-character's computed value as
// getComputedStyle writes it: auto, or the string quoted.
func hyphenCharacterOf(_ *ctx, v []Component) string {
	if isWord(v[0], kwAuto) {
		return kwAuto
	}

	return cssString(v[0].Text)
}

// hyphenChars is hyphenate-limit-chars' computed value: the second limit
// auto when unsaid, the third the second, and what follows from the
// others left unsaid.
func (x *ctx) hyphenChars(v []Component) computed.HyphenChars {
	chars := computed.HyphenChars{Count: len(v)}
	for i, c := range v {
		if isWord(c, kwAuto) {
			chars.Limits[i] = computed.HyphenLimit{Auto: true}
			continue
		}
		chars.Limits[i] = computed.HyphenLimit{N: x.whole(c)}
	}
	if len(v) < 2 {
		chars.Limits[1] = computed.HyphenLimit{Auto: true}
	}
	if len(v) < 3 {
		chars.Limits[2] = chars.Limits[1]
	}

	return unsaid(chars)
}

// unsaid is chars with the limits that follow from the others left
// unsaid: a third that is the second, then a second that is auto.
func unsaid(chars computed.HyphenChars) computed.HyphenChars {
	if chars.Count == 3 && chars.Limits[2] == chars.Limits[1] {
		chars.Count = 2
	}
	if chars.Count == 2 && chars.Limits[1].Auto {
		chars.Count = 1
	}

	return chars
}

// hyphenLines is hyphenate-limit-lines' computed value.
func (x *ctx) hyphenLines(v []Component) computed.HyphenLines {
	if isWord(v[0], kwNoLimit) {
		return computed.HyphenLines{NoLimit: true}
	}

	return computed.HyphenLines{N: max(x.whole(v[0]), 0)}
}

// hyphenCharsMoving interpolates the limits one by one as integers, when
// each is a number in both or auto in both.
//
//nolint:gochecknoglobals // an interpolation, fixed
var hyphenCharsMoving = interp[computed.HyphenChars]{
	lerp: func(a, b computed.HyphenChars, t float32) (computed.HyphenChars, bool) {
		moved := computed.HyphenChars{Count: 3}
		for i := range moved.Limits {
			from, to := a.Limits[i], b.Limits[i]
			if from.Auto != to.Auto {
				return a, false
			}
			moved.Limits[i] = computed.HyphenLimit{Auto: from.Auto, N: roundInt(lerpf(float32(from.N), float32(to.N), t))}
		}
		return unsaid(moved), true
	},
	equal: same[computed.HyphenChars],
}

// hyphenLinesMoving interpolates a number of lines as an integer; no-limit
// flips.
//
//nolint:gochecknoglobals // an interpolation, fixed
var hyphenLinesMoving = interp[computed.HyphenLines]{
	lerp: func(a, b computed.HyphenLines, t float32) (computed.HyphenLines, bool) {
		if a.NoLimit || b.NoLimit {
			return a, false
		}
		n := max(roundInt(lerpf(float32(a.N), float32(b.N), t)), 0)
		return computed.HyphenLines{N: n}, true
	},
	equal: same[computed.HyphenLines],
}

// roundInt is v to the nearest integer, halves up, as CSS rounds an
// interpolated integer.
func roundInt(v float32) int {
	return int(math.Floor(float64(v) + 0.5))
}

// hyphenCharsText is hyphenate-limit-chars as getComputedStyle writes
// it: the limits said.
func hyphenCharsText(s *computed.Computed) string {
	chars := s.Hyphenation.Chars
	words := make([]string, 0, chars.Count)
	for _, limit := range chars.Limits[:max(chars.Count, 1)] {
		if limit.Auto {
			words = append(words, kwAuto)
			continue
		}
		words = append(words, strconv.Itoa(limit.N))
	}

	return strings.Join(words, " ")
}

// hyphenLinesText is hyphenate-limit-lines as getComputedStyle writes it.
func hyphenLinesText(s *computed.Computed) string {
	lines := s.Hyphenation.Lines
	if lines.NoLimit {
		return kwNoLimit
	}

	return strconv.Itoa(lines.N)
}
