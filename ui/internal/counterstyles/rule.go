// Package counterstyles defines counter styles by rules, and works out the
// style each name stands for: what an @counter-style rule says, without its
// text.
package counterstyles

import "github.com/lantervale/ember/ui/internal/computed"

const decimal = "decimal"

// Rule defines the counter style of a name by its descriptors. Those it leaves
// out are the style's it extends, or the initial ones.
type Rule struct {
	name    string
	extends string
	// style holds the descriptors given, each read only when it is in given.
	style computed.CounterStyle
	given descriptors
}

// NewRule is the rule named name; the last of two descriptors of a kind wins.
func NewRule(name string, given ...Descriptor) *Rule {
	r := &Rule{name: name}
	for _, give := range given {
		give(r)
	}

	return r
}

// Name is the counter style r defines.
func (r *Rule) Name() string { return r.name }

type descriptors uint16

const (
	symbols descriptors = 1 << iota
	additive
	negative
	prefix
	suffix
	ranges
	pad
	fallback
)

func (r *Rule) gives(d descriptors) bool { return r.given&d != 0 }

// Descriptor is one descriptor of a Rule.
type Descriptor func(*Rule)

// System makes a rule count as system does. first is the value
// computed.CounterFixed begins at.
func System(system computed.CounterSystem, first int) Descriptor {
	return func(r *Rule) {
		r.extends = ""
		r.style.System = system
		r.style.First = first
		r.style.Longhand = nil
	}
}

// Longhand makes a rule write values in words.
func Longhand(words *computed.Longhand) Descriptor {
	return func(r *Rule) {
		System(computed.CounterLonghand, 0)(r)
		r.style.Longhand = words
	}
}

// Extends makes a rule count as the style named name, with its descriptors.
func Extends(name string) Descriptor {
	return func(r *Rule) { r.extends = name }
}

// Symbols are what a rule's system writes with.
func Symbols(written ...string) Descriptor {
	return func(r *Rule) {
		r.style.Symbols = written
		r.given |= symbols
	}
}

// Additive are the weighted symbols computed.CounterAdditive writes with, the
// heaviest first.
func Additive(weighted ...computed.AdditiveSymbol) Descriptor {
	return func(r *Rule) {
		r.style.Additive = weighted
		r.given |= additive
	}
}

// Negative is written around a value below zero.
func Negative(before, after string) Descriptor {
	return func(r *Rule) {
		r.style.Negative = [2]string{before, after}
		r.given |= negative
	}
}

// Prefix is written before a marker.
func Prefix(s string) Descriptor {
	return func(r *Rule) {
		r.style.Prefix = s
		r.given |= prefix
	}
}

// Suffix is written after a marker.
func Suffix(s string) Descriptor {
	return func(r *Rule) {
		r.style.Suffix = s
		r.given |= suffix
	}
}

// Ranges are the values a rule writes itself, both bounds in; with none, those
// of its system.
func Ranges(bounds ...[2]int) Descriptor {
	return func(r *Rule) {
		r.style.Ranges = bounds
		r.given |= ranges
	}
}

// Pad fills a value shorter than length with symbol.
func Pad(length int, symbol string) Descriptor {
	return func(r *Rule) {
		r.style.Pad = length
		r.style.PadSymbol = symbol
		r.given |= pad
	}
}

// Fallback names the style that writes what a rule cannot.
func Fallback(name string) Descriptor {
	return func(r *Rule) {
		r.style.Fallback = name
		r.given |= fallback
	}
}

// own is the style of r's system and symbols, with the initial descriptors;
// nil when it has too few symbols.
func (r *Rule) own() *computed.CounterStyle {
	style := &computed.CounterStyle{
		System:   r.style.System,
		First:    r.style.First,
		Longhand: r.style.Longhand,
		Symbols:  r.style.Symbols,
		Additive: r.style.Additive,
		Negative: [2]string{"-"},
		Suffix:   ". ",
		Fallback: decimal,
	}
	if !EnoughSymbols(style) {
		return nil
	}

	return style
}

// describe gives style the descriptors r gives.
func (r *Rule) describe(style *computed.CounterStyle) {
	if r.gives(negative) {
		style.Negative = r.style.Negative
	}
	if r.gives(prefix) {
		style.Prefix = r.style.Prefix
	}
	if r.gives(suffix) {
		style.Suffix = r.style.Suffix
	}
	if r.gives(ranges) {
		style.Ranges = r.style.Ranges
	}
	if r.gives(pad) {
		style.Pad = r.style.Pad
		style.PadSymbol = r.style.PadSymbol
	}
	if r.gives(fallback) {
		style.Fallback = r.style.Fallback
	}
}

// EnoughSymbols reports whether style has the symbols its system needs.
func EnoughSymbols(style *computed.CounterStyle) bool {
	switch style.System {
	case computed.CounterAlphabetic, computed.CounterNumeric:
		return len(style.Symbols) >= 2
	case computed.CounterAdditive:
		return len(style.Additive) > 0
	case computed.CounterLonghand, computed.CounterEthiopic:
		return true
	case computed.CounterCyclic, computed.CounterFixed, computed.CounterSymbolic:
	}

	return len(style.Symbols) > 0
}
