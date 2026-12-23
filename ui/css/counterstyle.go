package css

import (
	_ "embed"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/counterstyles"
)

// predefinedStyles are the counter styles CSS Counter Styles predefines,
// as its own @counter-style rules, read as the user agent's.
//
//go:embed counterstyles.css
var predefinedStyles string

// predefinedSheet is the name of the sheet predefinedStyles is read as.
const predefinedSheet = "ember:counter-styles"

// CounterStyle is an @counter-style rule of a sheet.
type CounterStyle struct {
	rule *counterstyles.Rule
	// written is the rule as CSS.
	written string
	// media are the @media rules it stands in, as a Rule's.
	media []int
}

// fixedStyles are the counter styles no @counter-style may redefine.
//
//nolint:gochecknoglobals // a fixed list
var fixedStyles = []string{kwDecimal, kwDisc, kwSquare, kwCircle, "disclosure-open", "disclosure-closed"}

// counterStyleDescriptors read each descriptor of an @counter-style. speak-as
// only stays in the rule's text: nothing speaks here.
//
//nolint:gochecknoglobals // lookup table
var counterStyleDescriptors = map[string]func([]Component) (counterstyles.Descriptor, error){
	"system":           readSystem,
	"symbols":          readSymbols,
	"additive-symbols": readAdditiveSymbols,
	"negative":         readNegative,
	"prefix":           readOneSymbol(counterstyles.Prefix),
	"suffix":           readOneSymbol(counterstyles.Suffix),
	"range":            readRange,
	"pad":              readPad,
	"fallback":         readFallback,
	"speak-as":         readSpeakAs,
}

// counterStyle reads an @counter-style rule: a name, then a block of
// descriptors. A descriptor that doesn't check is dropped, as Chrome
// drops it.
func (p *parser) counterStyle(t Token, in scope) {
	prelude, block := p.prelude()
	if !block {
		p.warnf(t.Pos, "@counter-style has no { block }")
		return
	}
	name := items(prelude)
	if len(name) != 1 || checkStyleName(name) != nil {
		p.warnf(t.Pos, "@counter-style: %q is no counter style name; the rule is dropped", strings.TrimSpace(join(prelude)))
		p.skipBlock()
		return
	}
	defined := styleName(name[0].Text)
	if slices.Contains(fixedStyles, defined) && p.sheet.Name != predefinedSheet {
		p.warnf(t.Pos, "@counter-style %s: %s can't be redefined; the rule is dropped", defined, defined)
		p.skipBlock()
		return
	}
	var body []Component
	for k := p.peek().Kind; k != EOF && k != RBrace; k = p.peek().Kind {
		body = append(body, p.component())
	}
	p.next()
	var given []counterstyles.Descriptor
	written := map[string][]Component{}
	for _, part := range splitOn(body, func(c Component) bool { return c.Kind == Semicolon }) {
		part = trim(part)
		if len(part) == 0 {
			continue
		}
		v := trim(part[1:])
		if part[0].Kind != Ident || len(v) < 2 || v[0].Kind != Colon {
			p.warnf(part[0].Pos, "expected a descriptor in @counter-style")
			continue
		}
		desc := strings.ToLower(part[0].Text)
		read, ok := counterStyleDescriptors[desc]
		if !ok {
			p.warnf(part[0].Pos, "@counter-style: %s is no descriptor", part[0].Text)
			continue
		}
		v = items(trim(v[1:]))
		if desc == "system" && p.sheet.Name == predefinedSheet {
			read = readPredefinedSystem
		}

		descriptor, err := read(v)
		if err != nil {
			p.warnf(part[0].Pos, "@counter-style %s: %s: %v", defined, desc, err)
			continue
		}
		written[desc] = v
		if descriptor != nil {
			given = append(given, descriptor)
		}
	}

	p.sheet.CounterStyles = append(p.sheet.CounterStyles, CounterStyle{
		rule:    counterstyles.NewRule(defined, given...),
		written: writtenCounterStyle(defined, written),
		media:   in.media,
	})
}

// String is the rule as CSS.
func (cs *CounterStyle) String() string { return cs.written }

func writtenCounterStyle(name string, descriptors map[string][]Component) string {
	var b strings.Builder
	b.WriteString("@counter-style " + name + " {")
	for _, descriptor := range slices.Sorted(maps.Keys(descriptors)) {
		value := descriptors[descriptor]
		parts := make([]string, len(value))
		for i, c := range value {
			parts[i] = c.String()
		}
		text := strings.ReplaceAll(strings.Join(parts, " "), " ,", ",")
		b.WriteString(" " + descriptor + ": " + text + ";")
	}
	b.WriteString(" }")

	return b.String()
}

// styleName is a counter style's name as written: those CSS predefines
// are matched whatever their case.
func styleName(s string) string {
	if l := strings.ToLower(s); predefinedNames()[l] || l == kwNone {
		return l
	}
	return s
}

func checkStyleName(v []Component) error {
	if len(v) != 1 || v[0].Kind != Ident || isWord(v[0], kwNone, "initial", "inherit", "unset", "default", "revert",
		"revert-layer") {
		return fmt.Errorf("expected a counter style's name")
	}
	return nil
}

func readSystem(v []Component) (counterstyles.Descriptor, error) {
	switch {
	case len(v) == 1 && isWord(v[0], "cyclic", "numeric", "alphabetic", "symbolic", "additive", kwFixed):
		return counterstyles.System(systemOf(v)), nil
	case len(v) == 2 && isWord(v[0], kwFixed) && v[1].Kind == Number && v[1].Int:
		return counterstyles.System(systemOf(v)), nil
	case len(v) == 2 && isWord(v[0], "extends") && checkStyleName(v[1:]) == nil:
		return counterstyles.Extends(styleName(v[1].Text)), nil
	}

	return nil, fmt.Errorf("expected cyclic, numeric, alphabetic, symbolic, additive, fixed or extends a name")
}

// readPredefinedSystem also takes the systems only the predefined styles name.
func readPredefinedSystem(v []Component) (counterstyles.Descriptor, error) {
	system, words, internal := internalSystem(v)
	switch {
	case !internal:
		return readSystem(v)
	case words == nil:
		return counterstyles.System(system, 0), nil
	}

	return counterstyles.Longhand(words), nil
}

func isSymbol(c Component) bool { return c.Kind == String || c.Kind == Ident }

func allSymbols(v []Component) bool {
	return !slices.ContainsFunc(v, func(c Component) bool { return !isSymbol(c) })
}

func readSymbols(v []Component) (counterstyles.Descriptor, error) {
	if len(v) == 0 || !allSymbols(v) {
		return nil, fmt.Errorf("expected strings or names; ui takes no picture for a symbol")
	}

	written := make([]string, len(v))
	for i, c := range v {
		written[i] = c.Text
	}

	return counterstyles.Symbols(written...), nil
}

func readNegative(v []Component) (counterstyles.Descriptor, error) {
	if len(v) < 1 || len(v) > 2 || !allSymbols(v) {
		return nil, fmt.Errorf("expected one or two symbols")
	}

	after := ""
	if len(v) == 2 {
		after = v[1].Text
	}

	return counterstyles.Negative(v[0].Text, after), nil
}

func readOneSymbol(
	descriptor func(string) counterstyles.Descriptor,
) func([]Component) (counterstyles.Descriptor, error) {
	return func(v []Component) (counterstyles.Descriptor, error) {
		if len(v) != 1 || !isSymbol(v[0]) {
			return nil, fmt.Errorf("expected a string or a name")
		}

		return descriptor(v[0].Text), nil
	}
}

func readFallback(v []Component) (counterstyles.Descriptor, error) {
	if err := checkStyleName(v); err != nil {
		return nil, err
	}

	return counterstyles.Fallback(styleName(v[0].Text)), nil
}

func readSpeakAs(v []Component) (counterstyles.Descriptor, error) {
	if len(v) != 1 || v[0].Kind != Ident {
		return nil, fmt.Errorf("expected auto, bullets, numbers, words, spell-out or a counter style's name")
	}

	return nil, nil //nolint:nilnil // it is checked, and says nothing of how values are written
}

func readAdditiveSymbols(v []Component) (counterstyles.Descriptor, error) {
	var symbols []computed.AdditiveSymbol
	last := math.MaxInt
	for _, part := range splitOn(v, func(c Component) bool { return c.Kind == Comma }) {
		weight, symbol, ok := weighted(part)
		if !ok {
			return nil, fmt.Errorf("expected a whole number at least 0 and a symbol, found %q", join(part))
		}
		if weight >= last {
			return nil, fmt.Errorf("the weights must go down")
		}
		last = weight
		symbols = append(symbols, computed.AdditiveSymbol{Weight: weight, Symbol: symbol})
	}

	return counterstyles.Additive(symbols...), nil
}

// weighted reads a whole number at least 0 and a symbol, in either order,
// as additive-symbols and pad take them: a math function of numbers
// rounds to the nearest and counts as 0 below it.
func weighted(part []Component) (int, string, bool) {
	if len(part) != 2 {
		return 0, "", false
	}
	n, s := part[0], part[1]
	if isSymbol(n) {
		n, s = s, n
	}
	if !isSymbol(s) {
		return 0, "", false
	}
	if n.Kind == Function {
		d, err := parseDim(n)
		if err != nil || !d.IsNumber() {
			return 0, "", false
		}
		v := math.Floor(d.Absolute(&Units{}).Resolve(0) + 0.5)
		if math.IsNaN(v) {
			v = 0
		}
		return int(max(0, min(v, math.MaxInt32))), s.Text, true
	}
	if n.Kind != Number || !n.Int || n.Num < 0 {
		return 0, "", false
	}
	return int(n.Num), s.Text, true
}

func readPad(v []Component) (counterstyles.Descriptor, error) {
	length, symbol, ok := weighted(v)
	if !ok {
		return nil, fmt.Errorf("expected a whole number at least 0 and a symbol")
	}

	return counterstyles.Pad(length, symbol), nil
}

func readRange(v []Component) (counterstyles.Descriptor, error) {
	if len(v) == 1 && isWord(v[0], kwAuto) {
		return counterstyles.Ranges(), nil
	}

	var ranges [][2]int
	for _, part := range splitOn(v, func(c Component) bool { return c.Kind == Comma }) {
		r, ok := bounds(part)
		if !ok {
			return nil, fmt.Errorf("expected auto, or pairs of whole numbers or infinite, found %q", join(part))
		}
		if r[0] > r[1] {
			return nil, fmt.Errorf("a range's lower bound is above its upper one")
		}
		ranges = append(ranges, r)
	}

	return counterstyles.Ranges(ranges...), nil
}

func bounds(part []Component) ([2]int, bool) {
	if len(part) != 2 {
		return [2]int{}, false
	}
	var r [2]int
	for i, c := range part {
		switch {
		case isWord(c, "infinite"):
			r[i] = computed.Infinite
			if i == 0 {
				r[i] = -computed.Infinite
			}
		case c.Kind == Number && c.Int:
			r[i] = int(c.Num)
		default:
			return r, false
		}
	}
	return r, true
}

//nolint:gochecknoglobals // the predefined styles' names, read once
var predefinedNames = sync.OnceValue(func() map[string]bool {
	names := map[string]bool{}
	for line := range strings.SplitSeq(predefinedStyles, "\n") {
		if name, ok := strings.CutPrefix(line, "@counter-style "); ok {
			names[strings.Fields(name)[0]] = true
		}
	}
	return names
})

func systemOf(v []Component) (computed.CounterSystem, int) {
	if len(v) == 0 {
		return computed.CounterSymbolic, 0
	}
	switch strings.ToLower(v[0].Text) {
	case "cyclic":
		return computed.CounterCyclic, 0
	case "numeric":
		return computed.CounterNumeric, 0
	case "alphabetic":
		return computed.CounterAlphabetic, 0
	case "additive":
		return computed.CounterAdditive, 0
	case kwFixed:
		if len(v) == 2 {
			return computed.CounterFixed, int(v[1].Num)
		}
		return computed.CounterFixed, 1
	}
	return computed.CounterSymbolic, 0
}
