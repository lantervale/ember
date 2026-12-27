package rules

// valueOf is what a declaration gives a variable that it sets to the value of another.
type valueOf struct{ variable *Variable }

// NewSetFrom gives v, on an element and everything below it, the value source has on that
// element.
func NewSetFrom(v, source *Variable) Declaration {
	return NewDeclaration(Parts{
		Name:      v.Name(),
		Specified: valueOf{variable: source},
		Read:      true,
		Variables: []*Variable{v, source},
	})
}

// SetFrom is the variable whose value d gives the one it sets, nil for any other
// declaration.
func (d *Declaration) SetFrom() *Variable {
	given, _ := d.parts.Specified.(valueOf)

	return given.variable
}
