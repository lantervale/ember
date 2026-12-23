package rules

// Hint is what an attribute says of the look of its element, as bgcolor does of
// a cell's background. Its declarations are the author's, under every rule of
// every sheet (decision 0092).
type Hint struct {
	// Elements are the names of the elements it is read on.
	Elements  []string
	Attribute string
	// Declares gives the declarations value stands for, none for a value that
	// says nothing. The same value always gives the same declarations.
	Declares func(value string) []Declaration
}
