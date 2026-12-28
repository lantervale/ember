package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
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

// SpecifiedOf is d's value as the CSSOM serializes it: as written, but
// for its surrounding spaces, for a custom property and for a value
// holding var(), which is read only once substituted.
func SpecifiedOf(d Declaration) string {
	value := writtenValue(&d)
	if strings.HasPrefix(d.Name(), "--") || hasVar(value) && !onlyPlaced(value) {
		return asWritten(trimSpace(value))
	}

	return Specified(d.WrittenName(), value)
}

// DeclaredLonghands are the properties d sets, as a page's script reads them
// back: a shorthand's longhands, in the order CSS gives them, or d alone.
// A shorthand holding var() stands alone, as its longhands are known
// only once it is substituted.
func DeclaredLonghands(d Declaration) []Longhand {
	long, ok := properties.Shorthands[d.Name()]
	if !ok || sourceOf(&d).substituted() {
		return []Longhand{{Name: d.WrittenName(), Value: SpecifiedOf(d)}}
	}

	given := items(sourceOf(&d).value())
	shares, _ := expand(d.Name(), given)
	out := make([]Longhand, 0, len(long))
	for _, physical := range long {
		name := physical
		if d.Flow() {
			name = logicalNames[physical]
		}
		value := longhandValue(&d, given, name, shares[physical])
		out = append(out, Longhand{Name: name, Value: value})
	}

	return out
}

// longhandValue is what a script reads back from the longhand name, whose
// share of the shorthand d, given a value, is share: a CSS-wide keyword given
// to the shorthand as it was written, nothing from a system font (Chrome keeps
// `font: menu` whole), else the longhand's value.
func longhandValue(d *Declaration, given []Component, name string, share []Component) string {
	if len(given) == 1 && given[0].Kind == Ident && cssWide(given[0].Text) {
		return strings.ToLower(given[0].Text)
	}
	if d.Name() == computed.ShortFont {
		if _, system := systemFontForm(given); system {
			return ""
		}
	}

	return Specified(name, share)
}

// ShorthandOf is the shorthand property written from its longhands'
// values, as a script reads a shorthand whose longhands a style sets one
// by one, and as a copy folds them: a CSS-wide keyword they all hold, none
// where one holds such a keyword alone, else as the shorthand's declared
// writer writes them, the computed one's where it has no other; "" where
// they make no shorthand, or ui cannot write one. The values come in
// LonghandsOf's order.
func ShorthandOf(property string, values []string) string {
	physical := property
	if as, ok := properties.Logical[property]; ok {
		physical = as
	}
	write, ok := declaredShorthandText[physical]
	if !ok {
		write, ok = shorthandText[physical]
	}
	if !ok || len(values) != len(properties.Shorthands[physical]) {
		return ""
	}
	if wide, held := sharedWideKeyword(values); held {
		return wide
	}

	return write(values)
}

// sharedWideKeyword is the CSS-wide keyword every value is, true when
// one of them is such a keyword: "" when not all are it.
func sharedWideKeyword(values []string) (string, bool) {
	held := false
	for _, value := range values {
		if cssWide(value) {
			held = true
		}
	}
	if !held {
		return "", false
	}
	for _, value := range values[1:] {
		if value != values[0] {
			return "", true
		}
	}

	return values[0], true
}

// LonghandsOf are the longhands a shorthand sets, named as a page's
// script names them, in the order CSS gives them; nil for a longhand or
// a property CSS does not have.
func LonghandsOf(property string) []string {
	physical := property
	if as, ok := properties.Logical[property]; ok {
		physical = as
	}
	long, ok := properties.Shorthands[physical]
	if !ok {
		return nil
	}
	flow := physical != property || properties.FlowShorthands[property]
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
	m := make(map[string]string, len(properties.Logical))
	for name, physical := range properties.Logical {
		m[physical] = name
	}

	return m
}()
