package rules

import (
	"slices"
	"sync"
)

// Stylesheet is style rules in the order they are applied, under the name its
// warnings go by. It is shared, never changed: a copy is the same sheet, and the
// zero value is one of no rules.
type Stylesheet struct {
	kept *stylesheet
}

type stylesheet struct {
	name  string
	rules []Rule
	hints []Hint
	once  sync.Once
	// prepared is what the cascade reads of it, made once (Prepared).
	prepared any
}

// NewStylesheet is the sheet of rules named name.
func NewStylesheet(name string, rules ...Rule) Stylesheet {
	return Stylesheet{kept: &stylesheet{name: name, rules: rules}}
}

// Hinted is a sheet of the rules of s, under its name, where the attributes hints
// read style their elements too, after those s has.
func Hinted(s Stylesheet, hints ...Hint) Stylesheet {
	all := slices.Concat(HintsOf(s), hints)

	return Stylesheet{kept: &stylesheet{name: s.Name(), rules: s.Rules(), hints: all}}
}

// HintsOf are the hints of s, in their order.
func HintsOf(s Stylesheet) []Hint {
	if s.kept == nil {
		return nil
	}

	return s.kept.hints
}

// Name is the name its warnings go by.
func (s Stylesheet) Name() string {
	if s.kept == nil {
		return ""
	}

	return s.kept.name
}

// Rules are its rules, in the order they are applied.
func (s Stylesheet) Rules() []Rule {
	if s.kept == nil {
		return nil
	}

	return s.kept.rules
}

// Prepared is what prepare makes of the sheet the first time it is asked for,
// the same for every Document that takes it.
func (s Stylesheet) Prepared(prepare func() any) any {
	if s.kept == nil {
		return prepare()
	}
	s.kept.once.Do(func() { s.kept.prepared = prepare() })

	return s.kept.prepared
}
