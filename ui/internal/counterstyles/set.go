package counterstyles

import (
	"slices"

	"github.com/lantervale/ember/ui/internal/computed"
)

// Set is the counter styles some rules define over those of another set, each
// worked out the first time it is asked for.
type Set struct {
	rules    map[string]*Rule
	resolved map[string]*computed.CounterStyle
	// under is the set the names no rule of this one defines go to, nil for
	// the predefined styles.
	under *Set
}

// NewSet is the styles rules define over under's, the last of a name winning.
// The set under all others, whose own under is nil, defines decimal.
func NewSet(under *Set, rules ...*Rule) *Set {
	s := &Set{
		rules:    make(map[string]*Rule, len(rules)),
		resolved: map[string]*computed.CounterStyle{},
		under:    under,
	}
	for _, r := range rules {
		s.rules[r.name] = r
	}

	return s
}

// Represent writes n in the style name, or in its fallbacks where it cannot,
// decimal last.
func (s *Set) Represent(name string, n int) string {
	style := s.style(name)
	var tried []string
	for {
		text, ok := style.Represent(n)
		if ok {
			return text
		}

		tried = append(tried, style.Name)
		if slices.Contains(tried, style.Fallback) {
			style = s.decimal()
			continue
		}
		style = s.style(style.Fallback)
	}
}

// Marker is a list item's marker for n in the style name: n between the
// style's prefix and suffix.
func (s *Set) Marker(name string, n int) string {
	style := s.style(name)

	return style.Prefix + s.Represent(name, n) + style.Suffix
}

// style is the style name stands for, decimal when nothing defines it.
func (s *Set) style(name string) *computed.CounterStyle {
	if style := anonymous(name); style != nil {
		return style
	}
	if style := s.lookup(name, nil); style != nil {
		return style
	}

	return s.decimal()
}

// decimal is the predefined one, which no rule may define again.
func (s *Set) decimal() *computed.CounterStyle {
	for s.under != nil {
		s = s.under
	}

	return s.lookup(decimal, nil)
}

// lookup is the style name, nil when nothing defines it. extending are the
// names being worked out that extend it: a loop of them extends decimal.
func (s *Set) lookup(name string, extending []string) *computed.CounterStyle {
	if style, ok := s.resolved[name]; ok {
		return style
	}
	r := s.rules[name]
	if r == nil {
		if s.under == nil {
			return nil
		}

		return s.under.lookup(name, extending)
	}
	if slices.Contains(extending, name) {
		return nil
	}

	style := s.resolve(r, append(extending, name))
	s.resolved[name] = style

	return style
}

// resolve is r's style, nil when its system lacks the symbols it needs.
func (s *Set) resolve(r *Rule, extending []string) *computed.CounterStyle {
	var style *computed.CounterStyle
	if r.extends == "" {
		style = r.own()
	} else {
		style = s.extended(r, extending)
	}
	if style == nil {
		return nil
	}

	style.Name = r.name
	r.describe(style)

	return style
}

// extended is a copy of the style r extends, nil when r has symbols of its
// own.
func (s *Set) extended(r *Rule, extending []string) *computed.CounterStyle {
	if r.gives(symbols) || r.gives(additive) {
		return nil
	}

	base := s.lookup(r.extends, extending)
	if base == nil {
		base = s.decimal()
	}
	style := *base

	return &style
}
