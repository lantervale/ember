package rules

// Hint is what attributes say of the look of an element, as bgcolor does of a
// cell's background. Its declarations are the author's, under every rule of every
// sheet (decision 0092).
type Hint struct {
	// Elements are the names of its elements, OtherElements for those ember has none
	// for.
	Elements []string
	// From is the element whose attributes it reads.
	From HintCarrier
	// Attributes are the names it reads, in lower case, HintAttributes at most.
	Attributes []string
	// Declares gives the declarations for those of Attributes that are written, one
	// at least, in the order they are written in; none for values that say nothing.
	// The same ones always give the same declarations.
	Declares func(written []Attribute) []Declaration
}

// HintAttributes is how many attributes a hint reads at most.
const HintAttributes = 4

// Attribute is an attribute as an element carries it.
type Attribute struct {
	Name, Value string
}

// HintCarrier is the element whose attributes a hint reads.
type HintCarrier uint8

const (
	// OwnAttributes are those of the element hinted.
	OwnAttributes HintCarrier = iota
	// SourceAttributes are, for the size of a picture, those of the source element it
	// chose its picture by, when that has a width or a height.
	SourceAttributes
	// TableAttributes are those of the nearest table round a cell, a row, or a group
	// of rows or columns.
	TableAttributes
)

// OtherElements stands for every element whose name ember does not know.
const OtherElements = "*"
