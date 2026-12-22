package css

import (
	"errors"
	"fmt"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// A gap rule's insets (CSS Gaps) pull its ends in: at the container's
// edges (its caps) and where it meets a crossing gap (its junctions),
// at its start and at its end. Each is a length, a percentage, or
// overlap-join. The shorthands set them by part (-cap, -junction), by
// end (-start, -end), or all of them, caps first and junctions after a
// slash; rule-inset-… set the column and the row rules' at once.

const (
	kwOverlapJoin = "overlap-join"
	partCap       = "cap"
	partJunction  = "junction"
)

//nolint:gochecknoglobals // a grammar term, built once
var ruleInset = either(lengthPercent, words(kwOverlapJoin))

// ruleInsetParts are the part and the end of each inset longhand, by the
// suffix of its name.
//
//nolint:gochecknoglobals // the inset longhands' suffixes
var ruleInsetParts = map[string][2]string{
	"-cap-start":      {partCap, kwStart},
	"-cap-end":        {partCap, kwEnd},
	"-junction-start": {partJunction, kwStart},
	"-junction-end":   {partJunction, kwEnd},
}

// expandRuleInset splits any of the rule inset shorthands into the
// inset longhands it sets.
func expandRuleInset(name string, long []string, v []Component, out map[string][]Component) error {
	kind := name[strings.Index(name, "rule-inset")+len("rule-inset"):]
	values, err := ruleInsetValues(kind, v)
	if err != nil {
		return err
	}
	for _, l := range long {
		for suffix, part := range ruleInsetParts {
			if strings.HasSuffix(l, suffix) {
				out[l] = []Component{values[part]}
			}
		}
	}
	return nil
}

// ruleInsetValues reads a rule inset shorthand's value by its kind (the
// end of its name: "", -cap, -junction, -start or -end) into the inset
// of each part and end it sets.
func ruleInsetValues(kind string, v []Component) (map[[2]string]Component, error) {
	values := map[[2]string]Component{}
	switch kind {
	case "-start", "-end":
		if err := single(ruleInset)(v); err != nil {
			return nil, err
		}
		end := kind[1:]
		values[[2]string{partCap, end}] = v[0]
		values[[2]string{partJunction, end}] = v[0]
	case "-cap", "-junction":
		start, end, err := insetPair(v)
		if err != nil {
			return nil, err
		}
		part := kind[1:]
		values[[2]string{part, kwStart}] = start
		values[[2]string{part, kwEnd}] = end
	default:
		return values, capsAndJunctions(v, values)
	}
	return values, nil
}

// capsAndJunctions reads rule-inset's caps, then its junctions after a
// slash: the caps' where it has none.
func capsAndJunctions(v []Component, values map[[2]string]Component) error {
	halves := splitOn(v, isSlash)
	if len(halves) > 2 {
		return errors.New("rule-inset takes one slash at most")
	}
	capStart, capEnd, err := insetPair(halves[0])
	if err != nil {
		return err
	}
	junctionStart, junctionEnd := capStart, capEnd
	if len(halves) == 2 {
		junctionStart, junctionEnd, err = insetPair(halves[1])
		if err != nil {
			return err
		}
	}
	values[[2]string{partCap, kwStart}] = capStart
	values[[2]string{partCap, kwEnd}] = capEnd
	values[[2]string{partJunction, kwStart}] = junctionStart
	values[[2]string{partJunction, kwEnd}] = junctionEnd
	return nil
}

// insetPair is one or two insets, a start then an end: one alone stands
// for both.
func insetPair(v []Component) (Component, Component, error) {
	if len(v) < 1 || len(v) > 2 {
		return Component{}, Component{}, fmt.Errorf("expected 1 or 2 insets, found %d", len(v))
	}
	for _, c := range v {
		if err := ruleInset(c); err != nil {
			return Component{}, Component{}, err
		}
	}
	return v[0], v[len(v)-1], nil
}

// ruleInsetField is one inset longhand, read from the field get finds.
func ruleInsetField(get func(*computed.Computed) *computed.RuleInset) prop {
	return field(get, ruleInsetOf, insets)
}

func ruleInsetOf(x *ctx, v []Component) computed.RuleInset {
	if isWord(v[0], kwOverlapJoin) {
		return computed.RuleInset{OverlapJoin: true}
	}
	return computed.RuleInset{Length: x.length(v[0])}
}

// insets interpolate as lengths; overlap-join flips halfway.
//
//nolint:gochecknoglobals // an interpolation, fixed
var insets = interp[computed.RuleInset]{
	lerp: func(a, b computed.RuleInset, t float32) (computed.RuleInset, bool) {
		if a.OverlapJoin || b.OverlapJoin {
			return a, false
		}
		l, ok := anyLength.lerp(a.Length, b.Length, t)
		return computed.RuleInset{Length: l}, ok
	},
	equal: same[computed.RuleInset],
	add: func(a, b computed.RuleInset, accumulate bool) (computed.RuleInset, bool) {
		if a.OverlapJoin || b.OverlapJoin {
			return a, false
		}
		l, ok := anyLength.add(a.Length, b.Length, accumulate)
		return computed.RuleInset{Length: l}, ok
	},
}

// ruleInsetText is an inset as getComputedStyle writes it.
func ruleInsetText(in computed.RuleInset) string {
	if in.OverlapJoin {
		return kwOverlapJoin
	}
	return lengthValue(in.Length)
}

// insetLonghands are the inset longhands of the column and the row
// rules, with the field each is held in.
//
//nolint:gochecknoglobals,goconst // the inset longhands' fields
var insetLonghands = map[string]func(*computed.Computed) *computed.RuleInset{
	"column-rule-inset-cap-start": func(c *computed.Computed) *computed.RuleInset {
		return &c.ColumnRuleInsets.CapStart
	},
	"column-rule-inset-cap-end": func(c *computed.Computed) *computed.RuleInset {
		return &c.ColumnRuleInsets.CapEnd
	},
	"column-rule-inset-junction-start": func(c *computed.Computed) *computed.RuleInset {
		return &c.ColumnRuleInsets.JunctionStart
	},
	"column-rule-inset-junction-end": func(c *computed.Computed) *computed.RuleInset {
		return &c.ColumnRuleInsets.JunctionEnd
	},
	"row-rule-inset-cap-start": func(c *computed.Computed) *computed.RuleInset {
		return &c.RowRuleInsets.CapStart
	},
	"row-rule-inset-cap-end": func(c *computed.Computed) *computed.RuleInset {
		return &c.RowRuleInsets.CapEnd
	},
	"row-rule-inset-junction-start": func(c *computed.Computed) *computed.RuleInset {
		return &c.RowRuleInsets.JunctionStart
	},
	"row-rule-inset-junction-end": func(c *computed.Computed) *computed.RuleInset {
		return &c.RowRuleInsets.JunctionEnd
	},
}

var _ = writesInsets()

// writesInsets registers each inset longhand's writer, for its moving
// value.
func writesInsets() bool {
	for name, get := range insetLonghands {
		write := func(s *computed.Computed) string { return ruleInsetText(*get(s)) }
		writes(name, write, whileMoving)
	}
	return true
}
