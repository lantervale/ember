package css

import (
	"strings"
)

// Longhand is a property a declaration sets, named as a page's script
// names it, and its value serialized as the CSSOM serializes a
// specified value.
type Longhand struct {
	Name  string
	Value string
}

// specifiedForms write the specified values of the properties whose
// canonical form is their own, as Chrome serializes them; specified
// writes the others. Each family of properties registers its forms from
// a file of its own, specified_<family>.go, through specifiedForm.
//
//nolint:gochecknoglobals // the properties' forms, filled as the package starts
var specifiedForms = map[string]func(v []Component) string{}

// specifiedForm registers the form a property's specified value is
// serialized in; a package-level variable of its family's file calls it.
//
//nolint:unparam // the result lets a blank variable's declaration call it
func specifiedForm(property string, form func(v []Component) string) bool {
	specifiedForms[property] = form

	return true
}

// Specified is a specified value of the property as the CSSOM serializes
// it, as Chrome does: el.style's getPropertyValue reads it. A property
// with a canonical form of its own has it in specifiedForms.
func Specified(property string, value []Component) string {
	return specified(property, trimSpace(value))
}

// Specified is d's value as the CSSOM serializes it: as written, but
// for its surrounding spaces, for a custom property and for a value
// holding var(), which is read only once substituted.
func (d Declaration) Specified() string {
	if strings.HasPrefix(d.Name, "--") || hasVar(d.Value) {
		return asWritten(trimSpace(d.Value))
	}

	return Specified(d.written(), d.Value)
}

// Longhands are the properties d sets, as a page's script reads them
// back: a shorthand's longhands, in the order CSS gives them, or d alone.
// A shorthand holding var() stands alone, as its longhands are known
// only once it is substituted.
func (d Declaration) Longhands() []Longhand {
	long, ok := shorthands[d.Name]
	if !ok || hasVar(d.Value) {
		return []Longhand{{Name: d.written(), Value: d.Specified()}}
	}

	out := make([]Longhand, 0, len(long))
	for _, physical := range long {
		name := physical
		if d.flow {
			name = logicalNames[physical]
		}
		value := Specified(name, d.longhands[physical])
		out = append(out, Longhand{Name: name, Value: value})
	}

	return out
}

// written is the name d was written with.
func (d Declaration) written() string {
	if d.logical != "" {
		return d.logical
	}

	return d.Name
}

// LonghandsOf are the longhands a shorthand sets, named as a page's
// script names them, in the order CSS gives them; nil for a longhand or
// a property CSS does not have.
func LonghandsOf(property string) []string {
	physical := property
	if as, ok := logical[property]; ok {
		physical = as
	}
	long, ok := shorthands[physical]
	if !ok {
		return nil
	}
	flow := physical != property || flowShorthands[property]
	if !flow {
		return long
	}

	names := make([]string, 0, len(long))
	for _, name := range long {
		names = append(names, logicalNames[name])
	}

	return names
}

// logicalNames name each physical longhand as the logical one of
// horizontal left-to-right lines it stands for.
//
//nolint:gochecknoglobals // a fixed table
var logicalNames = func() map[string]string {
	m := make(map[string]string, len(logical))
	for name, physical := range logical {
		m[physical] = name
	}

	return m
}()
