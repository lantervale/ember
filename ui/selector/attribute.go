// Package selector names the elements a rule is for, written from Go with no
// text (decision 0299). The stylesheet language, css, reads its text into these
// selectors, and the engine matches elements against them alone: they are
// defined under ui/internal and named here by alias, with their constructors.
package selector

import "github.com/lantervale/ember/ui/internal/selectors"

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
func Attr(name string) Attribute { return selectors.Attr(name) }
