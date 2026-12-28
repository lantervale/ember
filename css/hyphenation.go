package css

import (
	"errors"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

const (
	kwNoLimit = "no-limit"
)

var (
	_ = writes(computed.PropHyphens, hyphensText, always)
	_ = writes(computed.PropHyphenateCharacter, hyphenCharacterText, always)
	_ = writes(computed.PropHyphenateChars, hyphenCharsText, always)
	_ = writes(computed.PropHyphenateLines, hyphenLinesText, always)
)

//nolint:gochecknoglobals // a lookup table
var hyphensNames = map[computed.Hyphens]string{
	computed.HyphensManual: "manual",
	computed.HyphensNone:   kwNone,
	computed.HyphensAuto:   kwAuto,
}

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

func hyphensText(s *computed.Computed) string { return hyphensNames[s.Hyphens] }

// hyphenCharacterText is hyphenate-character as getComputedStyle writes it:
// the string chosen, or auto.
func hyphenCharacterText(s *computed.Computed) string {
	if !s.HyphenChosen {
		return kwAuto
	}

	return cssString(s.HyphenChar)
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
