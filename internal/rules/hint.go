package rules

// Hint is what an attribute says of the look of its element, as bgcolor does of
// a cell's background. Its declarations are the author's, under every rule of
// every sheet (decision 0092).
type Hint struct {
	// Elements are the names of the elements it is read on.
	// Elements are the names of its elements, OtherElements for those ember has none
	// for.
	Elements  []string
	Attribute string
	// OfSource is set for the size of a picture: the source element it chose its
	// picture by gives it, when that has a width or a height.
	OfSource bool
	// Declares gives the declarations value stands for, none for a value that
	// says nothing. The same value always gives the same declarations.
	Declares func(value string) []Declaration
}

// OtherElements stands for every element whose name ember does not know.
const OtherElements = "*"
