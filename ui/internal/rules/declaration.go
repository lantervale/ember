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
	// Source is what the language keeps of the value; nil for none.
	Source Source
}

// Source is a value as the language that wrote it keeps it. The engine writes
// it back, and only that language opens it.
type Source interface {
	String() string
}

// NewDeclaration is the declaration made of parts.
func NewDeclaration(parts Parts) Declaration { return Declaration{parts: parts} }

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

// Source is what the language keeps of the value, nil for none.
func (d *Declaration) Source() Source { return d.parts.Source }

// String writes the declaration back as it was written, without its semicolon.
func (d *Declaration) String() string {
	text := d.WrittenName() + ": "
	if d.parts.Source != nil {
		text += d.parts.Source.String()
	}
	if d.parts.Important {
		text += " !important"
	}

	return text
}
