// Package rules holds what a stylesheet says: the declarations the style engine
// applies to the elements its selectors match. ui/style gives them their public
// names (decision 0299).
package rules

// Declaration is one property and the value given to it.
type Declaration struct {
	parts Parts
}

// Parts are what a declaration is made of.
type Parts struct {
	// Name is the property, in lower case but for a custom property's, which
	// keeps its case. A logical property goes by the physical one it is in
	// horizontal left-to-right lines.
	Name string
	// Logical is the name a logical property was written with, "" for a
	// physical one.
	Logical string
	// Flow is set when the value goes to the longhand Name stands for in the
	// element's writing-mode and direction.
	Flow      bool
	Important bool
	// Pos is where it stands in its sheet.
	Pos Pos
	// Origin is where its sheet is, for relative urls; nil for a style
	// attribute's.
	Origin *Origin
	// Keyword is the keyword of the cascade the value is, when it is one alone.
	Keyword Keyword
	// MayInherit is set when the value names inherit, alone or beside what is
	// replaced on each element.
	MayInherit bool
	// Specified is what the property reads of the value, whatever the element,
	// in the property's own type; Read says it was read.
	Specified any
	Read      bool
	// Longhands are, for a shorthand, what each longhand it sets reads of its
	// share of the value, by the longhand's name and in its own type; one that
	// is read on each element is left out.
	Longhands map[string]any
	// Late is the value when only an element can settle it (a Late of
	// the property's own type), nil for one read on every element alike;
	// Read is then false, as the value is read on each element.
	Late any
	// Variables are the variables of Go it names: the one it sets, or those its
	// late value reads.
	Variables []*Variable
	// Source is the value as the language that wrote it keeps it, which only
	// that language opens; nil for none.
	Source any
}

// NewDeclaration is the declaration made of parts.
func NewDeclaration(parts Parts) Declaration { return Declaration{parts: parts} }

// Important is d as !important makes it, over what later sheets say.
func Important(d Declaration) Declaration {
	d.parts.Important = true

	return d
}

// Name is the property, a logical one by the physical one it is in horizontal
// left-to-right lines.
func (d *Declaration) Name() string { return d.parts.Name }

// WrittenName is the property as it was written, a logical one by its own name.
func (d *Declaration) WrittenName() string {
	if d.parts.Logical != "" {
		return d.parts.Logical
	}

	return d.parts.Name
}

// Flow reports whether the value goes to the longhand Name stands for in the
// element's writing-mode and direction.
func (d *Declaration) Flow() bool { return d.parts.Flow }

// Important reports whether it is !important.
func (d *Declaration) Important() bool { return d.parts.Important }

// Pos is where it stands in its sheet.
func (d *Declaration) Pos() Pos { return d.parts.Pos }

// Origin is where its sheet is, nil for a style attribute's.
func (d *Declaration) Origin() *Origin { return d.parts.Origin }

// Keyword is the keyword of the cascade the value is, NoKeyword for any other
// value.
func (d *Declaration) Keyword() Keyword { return d.parts.Keyword }

// MayInherit reports whether the value names inherit, alone or beside what is
// replaced on each element.
func (d *Declaration) MayInherit() bool { return d.parts.MayInherit }

// Specified is what the property read of the value, in its own type; false when
// the value is read on each element.
func (d *Declaration) Specified() (any, bool) { return d.parts.Specified, d.parts.Read }

// SpecifiedFor is Specified for the longhand name, which the declaration sets
// itself or as a shorthand; false when its share is read on each element.
func (d *Declaration) SpecifiedFor(name string) (any, bool) {
	if d.parts.Read {
		return d.parts.Specified, d.parts.Name == name
	}

	specified, read := d.parts.Longhands[name]

	return specified, read
}

// Late is the value when only an element can settle it, a Late of the
// property's own type behind the interface; nil for any other value.
func (d *Declaration) Late() any { return d.parts.Late }

// Variables are the variables of Go it names: the one it sets, or those its late
// value reads.
func (d *Declaration) Variables() []*Variable { return d.parts.Variables }

// Source is the value as the language that wrote it keeps it, nil for none.
func (d *Declaration) Source() any { return d.parts.Source }
