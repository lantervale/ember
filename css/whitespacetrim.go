package css

import (
	"errors"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

const (
	kwNoWrap   = "nowrap"
	kwPreserve = "preserve"
)

var (
	_ = writes(computed.PropWhiteSpaceTrim, func(s *computed.Computed) string { return trimText(s.WhiteSpaceTrim) },
		always)
	_ = writesShorthand(computed.ShortWhiteSpace, whiteSpaceText)
	_ = specifiedForm(computed.ShortWhiteSpace, whiteSpaceForm)
	_ = specifiedForm(computed.PropWhiteSpaceTrim, trimForm)
)

//nolint:gochecknoglobals // white-space-trim's keywords, in its grammar's order
var trimWords = []string{"discard-before", "discard-after", "discard-inner"}

// whiteSpaceWords are the keywords of CSS 2's white-space, by the
// white-space-collapse and text-wrap-mode each stands for.
//
//nolint:gochecknoglobals // a lookup table
var whiteSpaceWords = map[[2]string]string{
	{kwCollapseSpaces, kwWrap}:   kwNormal,
	{kwCollapseSpaces, kwNoWrap}: kwNoWrap,
	{kwPreserve, kwNoWrap}:       "pre",
	{kwPreserve, kwWrap}:         "pre-wrap",
	{"preserve-breaks", kwWrap}:  "pre-line",
	{kwBreakSpaces, kwWrap}:      kwBreakSpaces,
}

var errTrim = errors.New("expected none, or discard-before, discard-after and discard-inner, each once")

// checkWhiteSpaceTrim is white-space-trim: none, or its discard
// keywords, each once, in any order.
func checkWhiteSpaceTrim(v []Component) error {
	given := items(v)
	if len(given) == 1 && isWord(given[0], kwNone) {
		return nil
	}
	_, err := trimOf(given)

	return err
}

// trimOf is the discard keywords given, in white-space-trim's order.
func trimOf(given []Component) ([]string, error) {
	seen := map[string]bool{}
	for _, c := range given {
		w := lowerWord(c)
		if c.Kind != Ident || !slices.Contains(trimWords, w) || seen[w] {
			return nil, errTrim
		}
		seen[w] = true
	}
	var out []string
	for _, w := range trimWords {
		if seen[w] {
			out = append(out, w)
		}
	}
	if len(out) == 0 {
		return nil, errTrim
	}

	return out, nil
}

// whiteSpaceTrimOf is white-space-trim's computed value: its keywords in
// the grammar's order, "" for none.
func whiteSpaceTrimOf(v []Component) string {
	words, err := trimOf(items(v))
	if err != nil {
		return ""
	}

	return strings.Join(words, " ")
}

func trimText(trim string) string {
	if trim == "" {
		return kwNone
	}

	return trim
}

// trimForm is a specified white-space-trim: its keywords in order.
func trimForm(v []Component) string {
	return trimText(whiteSpaceTrimOf(v))
}

// expandWhiteSpace reads white-space: one of CSS 2's keywords, or a
// white-space-collapse, a text-wrap-mode and white-space-trim's
// keywords, in any order.
func expandWhiteSpace(v []Component, out map[string][]Component) error {
	given := items(v)
	if len(given) == 1 && given[0].Kind == Ident {
		if ws, ok := whiteSpaces[lowerWord(given[0])]; ok {
			out[computed.PropCollapse] = []Component{word(collapseWord(ws.Collapse()))}
			out[computed.PropTextWrapMode] = []Component{word(map[bool]string{true: kwWrap, false: kwNoWrap}[ws.Wraps()])}
			out[computed.PropWhiteSpaceTrim] = []Component{word(kwNone)}
			return nil
		}
	}

	var trim []Component
	var rest []Component
	for _, c := range given {
		if slices.Contains(trimWords, lowerWord(c)) {
			trim = append(trim, c)
			continue
		}
		rest = append(rest, c)
	}
	if len(trim) > 0 {
		if _, err := trimOf(trim); err != nil {
			return err
		}
		out[computed.PropWhiteSpaceTrim] = trim
	}
	if len(rest) == 0 {
		return nil
	}

	return expandAnyOrder([]string{computed.PropCollapse, computed.PropTextWrapMode}, rest, out)
}

// whiteSpaceText is white-space as Chrome writes it from its longhands:
// CSS 2's keyword for the two it stands for when nothing is trimmed,
// otherwise the collapse and the wrap mode that are not the initial
// ones, then the trim.
func whiteSpaceText(v []string) string {
	collapse, mode, trim := v[0], v[1], v[2]
	if trim == kwNone || trim == "" {
		if keyword, ok := whiteSpaceWords[[2]string{collapse, mode}]; ok {
			return keyword
		}
		return collapse + " " + mode
	}

	var parts []string
	if collapse != kwCollapseSpaces {
		parts = append(parts, collapse)
	}
	if mode != kwWrap {
		parts = append(parts, mode)
	}
	parts = append(parts, trim)

	return strings.Join(parts, " ")
}

// whiteSpaceForm is a specified white-space as Chrome serializes it,
// from the longhands it sets.
func whiteSpaceForm(v []Component) string {
	out := map[string][]Component{}
	if err := expandWhiteSpace(v, out); err != nil {
		return specified("", v)
	}

	collapse := kwCollapseSpaces
	if c, ok := out[computed.PropCollapse]; ok {
		collapse = lowerWord(c[0])
	}
	mode := kwWrap
	if m, ok := out[computed.PropTextWrapMode]; ok {
		mode = lowerWord(m[0])
	}
	trim := trimForm(out[computed.PropWhiteSpaceTrim])

	return whiteSpaceText([]string{collapse, mode, trim})
}
