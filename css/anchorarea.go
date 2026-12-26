package css

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

const (
	kwSpanAll = "span-all"
)

// areaGroup is the set a position-area keyword belongs to: two keywords
// go together only when their sets do.
type areaGroup uint8

const (
	// eitherGroup is center and span-all, which go with any keyword.
	eitherGroup areaGroup = iota
	xGroup
	yGroup
	blockGroup
	inlineGroup
	selfBlockGroup
	selfInlineGroup
	// startEndGroup and selfStartEndGroup are start and end alone, whose
	// axis their place in the value gives them.
	startEndGroup
	selfStartEndGroup
)

// areaGroupOf is the set of the position-area keyword w, written in
// lower case.
func areaGroupOf(w string) (areaGroup, bool) {
	if _, ok := areaWordOf(w); !ok {
		return 0, false
	}
	plain := strings.TrimPrefix(w, "span-")
	switch {
	case w == kwCenter, w == kwSpanAll:
		return eitherGroup, true
	case plain == kwLeft, plain == kwRight, strings.HasPrefix(plain, "x-"), strings.HasPrefix(plain, "self-x-"):
		return xGroup, true
	case plain == kwTop, plain == kwBottom, strings.HasPrefix(plain, "y-"), strings.HasPrefix(plain, "self-y-"):
		return yGroup, true
	case strings.HasPrefix(plain, "block-"):
		return blockGroup, true
	case strings.HasPrefix(plain, "inline-"):
		return inlineGroup, true
	case strings.HasPrefix(plain, "self-block-"):
		return selfBlockGroup, true
	case strings.HasPrefix(plain, "self-inline-"):
		return selfInlineGroup, true
	case strings.HasPrefix(plain, "self-"):
		return selfStartEndGroup, true
	}
	return startEndGroup, true
}

// leads reports a set whose keyword is written first in a pair: the
// horizontal axis's, the block axis's.
func (g areaGroup) leads() bool {
	return g == xGroup || g == blockGroup || g == selfBlockGroup
}

// logical reports a set of keywords of the block or the inline axis,
// which compute to start and end alone.
func (g areaGroup) logical() bool {
	switch g {
	case blockGroup, inlineGroup, selfBlockGroup, selfInlineGroup:
		return true
	case eitherGroup, xGroup, yGroup, startEndGroup, selfStartEndGroup:
	}
	return false
}

// areaKeywords are the keywords of a position-area in lower case, with
// their sets: one, or two that go together.
func areaKeywords(v []Component) ([]string, []areaGroup, error) {
	v = items(v)
	bad := fmt.Errorf("position-area takes none or one or two area keywords, found %q", join(v))
	if len(v) < 1 || len(v) > 2 {
		return nil, nil, bad
	}
	var words []string
	var groups []areaGroup
	for _, c := range v {
		if c.Kind != Ident {
			return nil, nil, bad
		}
		word := strings.ToLower(c.Text)
		group, ok := areaGroupOf(word)
		if !ok {
			return nil, nil, bad
		}
		words = append(words, word)
		groups = append(groups, group)
	}
	if len(words) == 1 {
		return words, groups, nil
	}

	first, _ := areaWordOf(words[0])
	second, _ := areaWordOf(words[1])
	if !first.PairsWith(second) {
		return nil, nil, bad
	}

	return words, groups, nil
}

// areaText is a position-area as Chrome serialises it: the horizontal
// and the block axis's keyword first, a keyword said twice once, and
// span-all beside a keyword of one axis left out. Computed, a keyword of
// the block or inline axis is written as start or end alone, and start
// or end beside span-all takes the axis its place gives it.
func areaText(v []Component, onElement bool) string {
	words, groups, err := areaKeywords(v)
	if err != nil || len(words) == 1 {
		return specifiedWords(v)
	}
	first, second := words[0], words[1]
	firstGroup, secondGroup := groups[0], groups[1]
	if first == second {
		return first
	}

	switch {
	case firstGroup == eitherGroup && secondGroup == eitherGroup:
		return first + " " + second
	case firstGroup == eitherGroup:
		return areaBesideEither(second, secondGroup, first, false, onElement)
	case secondGroup == eitherGroup:
		return areaBesideEither(first, firstGroup, second, true, onElement)
	case firstGroup == startEndGroup, firstGroup == selfStartEndGroup:
		return first + " " + second
	}

	if secondGroup.leads() {
		first, second = second, first
	}
	if onElement && firstGroup.logical() {
		first = shortArea(first)
		second = shortArea(second)
	}
	if first == second {
		return first
	}
	return first + " " + second
}

// areaBesideEither is the keyword word of group g beside center or
// span-all, either, which stands after it when wordFirst.
func areaBesideEither(word string, g areaGroup, either string, wordFirst, onElement bool) string {
	ambiguous := g == startEndGroup || g == selfStartEndGroup
	written := either + " " + word
	if wordFirst {
		written = word + " " + either
	}

	switch {
	case ambiguous && either == kwSpanAll && onElement && wordFirst:
		return onAxis(word, "block-")
	case ambiguous && either == kwSpanAll && onElement:
		return onAxis(word, "inline-")
	case ambiguous:
		return written
	case either == kwSpanAll:
		return word
	}

	if onElement && g.logical() {
		word = shortArea(word)
	}
	if g.leads() {
		return word + " center"
	}
	return "center " + word
}

// shortArea is a keyword of the block or the inline axis without its
// axis: span-block-start is span-start.
func shortArea(word string) string {
	word = strings.Replace(word, "block-", "", 1)
	return strings.Replace(word, "inline-", "", 1)
}

// onAxis is start or end, word, of the axis named by axis, "block-" or
// "inline-": span-self-start is span-self-block-start.
func onAxis(word, axis string) string {
	at := strings.LastIndex(word, "start")
	if at < 0 {
		at = strings.LastIndex(word, "end")
	}
	return word[:at] + axis + word[at:]
}

// specifiedWords is v's identifiers in lower case, one space apart.
func specifiedWords(v []Component) string {
	var words []string
	for _, c := range items(v) {
		words = append(words, strings.ToLower(c.Text))
	}
	return strings.Join(words, " ")
}

// areaDeclared is an area given from Go as a declaration says it: none, or its words
// in the order given, which read back as the same value.
func areaDeclared(area values.Area) string {
	if area.Count == 0 {
		return kwNone
	}

	words := make([]string, area.Count)
	for i := range words {
		words[i] = areaWordText(area.Words[i])
	}

	return strings.Join(words, " ")
}

// areaWordText is the keyword w is read from.
func areaWordText(w values.AreaWord) string {
	switch w.Span {
	case computed.CenterTrack:
		return kwCenter
	case computed.SpanAll:
		return kwSpanAll
	}

	span := ""
	if w.Span.From != w.Span.To {
		span = "span-"
	}
	toStart := w.Span.From == 0
	if !w.Logical {
		return span + pageSide(w.Axis, toStart)
	}

	self := ""
	if w.Self {
		self = "self-"
	}
	side := "end"
	if toStart {
		side = "start"
	}

	return span + self + areaAxisText[w.Axis] + side
}

// pageSide is a side of the page along axis: left or right, top or bottom.
func pageSide(axis values.AreaAxis, toStart bool) string {
	switch {
	case axis == values.AreaXAxis && toStart:
		return kwLeft
	case axis == values.AreaXAxis:
		return kwRight
	case toStart:
		return kwTop
	}

	return kwBottom
}

// areaAxisText is how a keyword that counts from the start of a text names its axis.
//
//nolint:gochecknoglobals // a fixed table
var areaAxisText = [...]string{
	values.AreaAnyAxis:    "",
	values.AreaXAxis:      "x-",
	values.AreaYAxis:      "y-",
	values.AreaInlineAxis: "inline-",
	values.AreaBlockAxis:  "block-",
}
