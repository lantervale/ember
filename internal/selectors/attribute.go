// Package selectors holds the selectors the style engine matches elements
// against. ui/selector gives them their public names (decision 0299).
package selectors

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/dom"
)

// Attribute is an attribute selector: an element with the attribute, or with a
// value of it that compares as asked. Attr makes one, and each method returns
// a changed copy.
type Attribute struct {
	name, value string
	comparison  Comparison
	letterCase  Case
	// caseless is set for the attributes whose values HTML compares whatever
	// the case on its elements.
	caseless bool
	// everywhere asks for the attribute whatever its namespace, not for one of none, and space, when
	// set, for one of that namespace among them.
	everywhere bool
	space      *Space
}

// Comparison is how an attribute's value is compared with a selector's.
type Comparison byte

const (
	// Present asks for the attribute, whatever its value.
	Present Comparison = iota
	Equals
	Word
	Dash
	Starts
	Ends
	Contains
)

// Case is what a selector says of the case of the ASCII letters it compares.
type Case byte

const (
	// CaseByName leaves it to the attribute: HTML compares the values of some,
	// such as type, whatever their case.
	CaseByName Case = iota
	CaseInsensitive
	CaseSensitive
)

// Attr is the selector of the elements with the attribute name, [name] in CSS.
func Attr(name string) Attribute {
	name = ASCIILower(name)

	return Attribute{
		name:     name,
		caseless: caselessAttributes[name],
	}
}

// Equals asks for the whole value, [name="value"] in CSS.
func (a Attribute) Equals(value string) Attribute { return a.compared(Equals, value) }

// Word asks for value among the words of the attribute, [name~="value"] in CSS.
func (a Attribute) Word(value string) Attribute { return a.compared(Word, value) }

// Dash asks for value, alone or before a hyphen, [name|="value"] in CSS: "en"
// matches "en-GB".
func (a Attribute) Dash(value string) Attribute { return a.compared(Dash, value) }

// Starts asks for value at the start, [name^="value"] in CSS.
func (a Attribute) Starts(value string) Attribute { return a.compared(Starts, value) }

// Ends asks for value at the end, [name$="value"] in CSS.
func (a Attribute) Ends(value string) Attribute { return a.compared(Ends, value) }

// Contains asks for value anywhere, [name*="value"] in CSS.
func (a Attribute) Contains(value string) Attribute { return a.compared(Contains, value) }

func (a Attribute) compared(c Comparison, value string) Attribute {
	a.comparison = c
	a.value = value

	return a
}

// CaseInsensitive compares ASCII letters whatever their case, the i flag of
// CSS.
func (a Attribute) CaseInsensitive() Attribute {
	a.letterCase = CaseInsensitive

	return a
}

// CaseSensitive compares letters with their case, even on an attribute HTML
// compares without, the s flag of CSS.
func (a Attribute) CaseSensitive() Attribute {
	a.letterCase = CaseSensitive

	return a
}

// Everywhere is a, asked for whatever its namespace, [*|name] in CSS, where [name] asks for one
// of none. It is no method, as ui/selector has no name for it.
func Everywhere(a Attribute) Attribute {
	a.everywhere = true

	return a
}

// IsEverywhere reports an attribute asked for whatever its namespace, or in one (Within).
func IsEverywhere(a Attribute) bool { return a.everywhere }

// Name is the attribute's name, in lower case.
func (a Attribute) Name() string { return a.name }

// Comparison is how the value is compared.
func (a Attribute) Comparison() Comparison { return a.comparison }

// Value is what the attribute's value is compared with, empty for Present.
func (a Attribute) Value() string { return a.value }

// Case is what the selector says of the case.
func (a Attribute) Case() Case { return a.letterCase }

// Matches reports whether e has the attribute, with a value that compares as
// asked.
func (a Attribute) Matches(e *dom.Node) bool {
	if a.everywhere {
		return slices.ContainsFunc(dom.AttributesOf(e), func(written dom.Attribute) bool {
			local := written.Local()
			named := local == a.name || !dom.OfHTML(e) && strings.EqualFold(local, a.name)

			return named && a.among(e, written) && a.compares(e, written.Value)
		})
	}
	value, ok := dom.SheetAttr(e, a.name)

	return ok && a.compares(e, value)
}

// compares reports whether a value of the attribute on e compares as asked.
func (a Attribute) compares(e *dom.Node, value string) bool {
	if a.comparison == Present {
		return true
	}

	want := a.value
	if a.ignoresCaseOn(e) {
		value = ASCIILower(value)
		want = ASCIILower(want)
	}

	return a.comparison.holds(value, want)
}

func (a Attribute) ignoresCaseOn(e *dom.Node) bool {
	if a.letterCase == CaseByName {
		return a.caseless && !a.everywhere && dom.OfHTML(e)
	}

	return a.letterCase == CaseInsensitive
}

func (c Comparison) holds(value, want string) bool {
	switch c {
	case Present:
		return true
	case Equals:
		return value == want
	case Word:
		isWord := want != "" && !strings.ContainsAny(want, " \t\n\f\r")
		return isWord && slices.Contains(strings.Fields(value), want)
	case Dash:
		return value == want || strings.HasPrefix(value, want+"-")
	case Starts:
		return want != "" && strings.HasPrefix(value, want)
	case Ends:
		return want != "" && strings.HasSuffix(value, want)
	case Contains:
		return want != "" && strings.Contains(value, want)
	}

	return false
}

// caselessAttributes are the attributes whose values a selector compares
// whatever the case on an HTML element: Chrome's list, HTML 4's.
//
//nolint:gochecknoglobals // lookup table
var caselessAttributes = func() map[string]bool {
	set := map[string]bool{}
	for _, name := range strings.Fields(`accept accept-charset align alink axis bgcolor charset checked clear codetype
		color compact declare defer dir direction disabled enctype face frame hreflang http-equiv lang language link
		media method multiple nohref noresize noshade nowrap readonly rel rev rules scope scrolling selected shape
		target text type valign valuetype vlink`) {
		set[name] = true
	}

	return set
}()
