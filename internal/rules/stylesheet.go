package rules

import (
	"slices"
	"sync"

	"github.com/lantervale/ember/internal/conditions"
)

// Stylesheet is style rules in the order they are applied, under the name its
// warnings go by. It is shared, never changed: a copy is the same sheet, and the
// zero value is one of no rules.
type Stylesheet struct {
	kept *stylesheet
}

type stylesheet struct {
	set  Set
	once sync.Once
	// prepared is what the cascade reads of it, made once (Prepared).
	prepared any
}

// Set is what a set of default rules is made of. A program's own set has rules
// alone; the rest is what the sets of html need and no public name says (decision
// 0305).
type Set struct {
	// Name is the name its warnings go by.
	Name string
	// Runs are its rules, in the order they are applied.
	Runs []Run
	// Family are the rules, before Runs, of a Document with no family of its own.
	Family []Run
	// Browsers are the rules of a Document whose sheets are read as a browser's, after
	// those of every set it is given.
	Browsers []Run
	// Keyframes are the frames its animations run through.
	Keyframes []KeyframeSet
	// Hints are the attributes that style their element.
	Hints []Hint
	// Needs is the set these rules correct, given before this one; the zero value is
	// none.
	Needs Stylesheet
}

// Run is a run of rules that hold in Media, nil for any.
type Run struct {
	Media *conditions.List
	Rules []Rule
}

// NewStylesheet is the sheet of rules named name.
func NewStylesheet(name string, rules ...Rule) Stylesheet {
	return NewSet(Set{
		Name: name,
		Runs: []Run{{Rules: rules}},
	})
}

// NewSet is set as a sheet.
func NewSet(set Set) Stylesheet {
	return Stylesheet{kept: &stylesheet{set: set}}
}

// SetOf is what s is made of.
func SetOf(s Stylesheet) Set {
	if s.kept == nil {
		return Set{}
	}

	return s.kept.set
}

// Hinted is a sheet of the rules of s, under its name, where the attributes hints
// read style their elements too, after those s has.
func Hinted(s Stylesheet, hints ...Hint) Stylesheet {
	set := SetOf(s)
	set.Hints = slices.Concat(set.Hints, hints)

	return NewSet(set)
}

// WithKeyframes is a sheet of the rules of s, under its name, that holds the frames of
// sets too, after those s has, for the animations of any sheet of a Document to run
// through. Of the sets of one name in a Document's sheets, the last is run.
func (s Stylesheet) WithKeyframes(sets ...KeyframeSet) Stylesheet {
	set := SetOf(s)
	set.Keyframes = slices.Concat(set.Keyframes, sets)

	return NewSet(set)
}

// HintsOf are the hints of s, in their order.
func HintsOf(s Stylesheet) []Hint { return SetOf(s).Hints }

// Name is the name its warnings go by.
func (s Stylesheet) Name() string { return SetOf(s).Name }

// Rules are its rules, in the order they are applied.
func (s Stylesheet) Rules() []Rule {
	var all []Rule
	for _, run := range SetOf(s).Runs {
		all = append(all, run.Rules...)
	}

	return all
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
