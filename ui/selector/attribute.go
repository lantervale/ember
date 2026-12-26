package selector

import "github.com/lantervale/ember/internal/selectors"

// Attribute is an attribute selector, made by Attr. Its methods compare the
// value (Equals, Word, Dash, Starts, Ends, Contains) and say whether case
// counts (CaseInsensitive, CaseSensitive), each returning a changed copy:
//
//	selector.Attr("type").Equals("text")
//	selector.Attr("href").Ends(".pdf").CaseInsensitive()
//
// Said neither way, case counts but for the attributes HTML compares without
// it, such as type.
type Attribute = selectors.Attribute

// Attr is the selector of the elements with the attribute name, [name] in CSS.
//
//go:noinline
func Attr(name string) Attribute { return selectors.Attr(name) }

// Comparison is how an attribute selector compares the value, as
// Attribute.Comparison reads it back.
type Comparison = selectors.Comparison

const (
	// Present asks for the attribute, whatever its value.
	Present  = selectors.Present
	Equals   = selectors.Equals
	Word     = selectors.Word
	Dash     = selectors.Dash
	Starts   = selectors.Starts
	Ends     = selectors.Ends
	Contains = selectors.Contains
)

// Case is what an attribute selector says of the case of letters, as
// Attribute.Case reads it back.
type Case = selectors.Case

const (
	// CaseByName leaves it to the attribute, as a selector told nothing does.
	CaseByName      = selectors.CaseByName
	CaseInsensitive = selectors.CaseInsensitive
	CaseSensitive   = selectors.CaseSensitive
)
