package css

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// alignGrammar is what one of the alignment properties takes, as Chrome reads it: words
// alone, positions an overflow position (safe or unsafe) may lead, and a baseline, first or
// last where last is taken.
// legacy takes legacy beside left, right or center, in either order.
type alignGrammar struct {
	alone, positions []string
	baseline, last   bool
	legacy           bool
}

//nolint:gochecknoglobals // the grammars
var (
	contentPositions = []string{kwCenter, kwStart, kwEnd, kwFlexStart, kwFlexEnd, kwFlowStart, kwFlowEnd}
	selfPositions    = append([]string{kwSelfStart, kwSelfEnd}, contentPositions...)
	distributions    = []string{kwSpaceBetween, kwSpaceAround, kwSpaceEvenly, kwStretch}
	alignItems       = alignGrammar{alone: []string{kwNormal, kwStretch}, positions: selfPositions, baseline: true,
		last: true}
	alignSelf = alignGrammar{alone: []string{kwAuto, kwNormal, kwStretch},
		positions: append([]string{kwAnchorCenter}, selfPositions...), baseline: true, last: true}
	justifyItems = alignGrammar{alone: []string{kwNormal, kwStretch, kwLegacy},
		positions: append([]string{kwLeft, kwRight}, selfPositions...), baseline: true, last: true, legacy: true}
	justifySelf = alignGrammar{alone: []string{kwAuto, kwNormal, kwStretch},
		positions: append([]string{kwLeft, kwRight, kwAnchorCenter}, selfPositions...), baseline: true, last: true}
	alignContent = alignGrammar{alone: append([]string{kwNormal}, distributions...), positions: contentPositions,
		baseline: true}
	justifyContent = alignGrammar{alone: append([]string{kwNormal}, distributions...),
		positions: append([]string{kwLeft, kwRight}, contentPositions...)}
)

const (
	kwFlexStart    = "flex-start"
	kwFlexEnd      = "flex-end"
	kwFlowStart    = "flow-start"
	kwFlowEnd      = "flow-end"
	kwAnchorCenter = "anchor-center"
	kwLegacy       = "legacy"
	kwSelfStart    = "self-start"
	kwSelfEnd      = "self-end"

	propAlignItems     = "align-items"
	propJustifyContent = "justify-content"
)

// check takes a whole value of g.
func (g alignGrammar) check(v []Component) error {
	switch {
	case len(v) == 1 && isWord(v[0], g.alone...):
		return nil
	case g.baseline && len(v) == 1 && isWord(v[0], kwBaseline):
		return nil
	case g.baseline && len(v) == 2 && isWord(v[1], kwBaseline) &&
		(isWord(v[0], "first") || g.last && isWord(v[0], "last")):
		return nil
	case g.legacy && legacySide(v) != "":
		return nil
	case len(v) == 2 && isWord(v[0], "safe", "unsafe"):
		v = v[1:]
	}
	if len(v) == 1 && isWord(v[0], g.positions...) {
		return nil
	}
	if len(v) == 0 {
		return errors.New("expected an alignment")
	}
	return fmt.Errorf("not an alignment: %q", spelled(v))
}

// alignOf is the alignment a value of a checked grammar computes to: first baseline is
// baseline, and anchor-center drops its overflow position.
func alignOf(v []Component) computed.Align {
	if side := legacySide(v); side != "" {
		return alignWords4[side]
	}
	if len(v) == 2 && isWord(v[1], "baseline") {
		if isWord(v[0], "last") {
			return computed.AlignLastBaseline
		}
		return computed.AlignBaseline
	}
	var overflow computed.Align
	if len(v) == 2 {
		if isWord(v[0], "safe") {
			overflow = computed.AlignSafe
		} else {
			overflow = computed.AlignUnsafe
		}
		v = v[1:]
	}
	k := alignWords4[strings.ToLower(v[0].Text)]
	if k == computed.AlignAnchorCenter {
		return k
	}
	return k | overflow
}

// justifyContentField is justify-content, described (describedAlign).
func justifyContentField(get func(*computed.Computed) *computed.Align) prop {
	return describedAlign(get).lateProp(reads(readJustifyContent))
}

// alignField is align-content, described (describedAlign).
func alignField(get func(*computed.Computed) *computed.Align) prop {
	return describedAlign(get).lateProp(reads(readAlign))
}

// selfAlignField is a self-alignment longhand, align-items, align-self,
// justify-items or justify-self, described (describedAlign).
func selfAlignField(get func(*computed.Computed) *computed.Align) prop {
	return describedAlign(get).lateProp(reads(readSelfAlign))
}

// selfAlignOf is the alignment a self-alignment value computes to: self-start,
// self-end, left and right keep the side they are taken on.
func selfAlignOf(v []Component) computed.Align {
	k := alignOf(v)
	switch strings.ToLower(v[len(v)-1].Text) {
	case kwSelfStart, kwSelfEnd:
		k |= computed.AlignOwnSide
	case kwLeft, kwRight:
		k |= computed.AlignLineSide
	}
	return k
}

// expandPlace splits a place-* value between its two longhands, as Chrome does: the first
// takes the longest start of the value it reads, the second the rest, or the same as the
// first when nothing is left (start for a justify-content the first's baseline can't be).
func expandPlace(long []string, v []Component, out map[string][]Component) error {
	for i := len(v); i > 0; i-- {
		first, rest := v[:i], v[i:]
		if checks[long[0]](first) != nil {
			continue
		}
		if len(rest) == 0 {
			rest = first
			if checks[long[1]](rest) != nil {
				rest = []Component{word("start")}
			}
		}
		if checks[long[1]](rest) != nil {
			continue
		}
		out[long[0]], out[long[1]] = first, rest
		return nil
	}
	return fmt.Errorf("not a %s value: %q", strings.Join(long, " and "), spelled(v))
}

// isAlignLonghand reports whether name is a longhand of place-items, place-content or
// place-self.
func isAlignLonghand(name string) bool {
	for short, longs := range shorthands {
		if strings.HasPrefix(short, "place-") && slices.Contains(longs, name) {
			return true
		}
	}
	return false
}

// alignComputed is how a written value of an alignment longhand reads computed, as
// Chrome writes it: first baseline as baseline, flex-start and flex-end as flow-start and
// flow-end, anchor-center without an overflow position, and legacy alone as normal.
func alignComputed(written string) string {
	words := strings.Fields(strings.ToLower(written))
	switch {
	case len(words) == 2 && words[0] == "first" && words[1] == kwBaseline:
		return kwBaseline
	case len(words) == 2 && words[1] == kwAnchorCenter:
		return kwAnchorCenter
	case len(words) == 1 && words[0] == kwLegacy:
		return kwNormal
	case len(words) == 2 && words[1] == kwLegacy:
		return kwLegacy + " " + words[0]
	}
	for i, w := range words {
		switch w {
		case kwFlexStart:
			words[i] = kwFlowStart
		case kwFlexEnd:
			words[i] = kwFlowEnd
		}
	}
	return strings.Join(words, " ")
}

// legacySide is the side of a legacy alignment, legacy beside left,
// right or center in either order; "" for another value.
func legacySide(v []Component) string {
	if len(v) != 2 {
		return ""
	}
	sides := []string{kwLeft, kwRight, kwCenter}
	switch {
	case isWord(v[0], kwLegacy) && isWord(v[1], sides...):
		return strings.ToLower(v[1].Text)
	case isWord(v[1], kwLegacy) && isWord(v[0], sides...):
		return strings.ToLower(v[0].Text)
	}
	return ""
}

func spelled(v []Component) string {
	parts := make([]string, len(v))
	for i, c := range v {
		parts[i] = c.String()
	}
	return strings.Join(parts, " ")
}
