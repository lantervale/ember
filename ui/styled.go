package ui

import (
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

// Styled gives an element a style.Style, or settings of its own, where it is made, as
// its style attribute does with text: over every rule of a sheet, but for an important
// one. SetStyled changes them while the element shows.
func Styled(given ...style.Given) Arg {
	return option(func(n *Node) {
		SetStyled(n, given...)
	})
}

// SetStyled gives n styles and settings of its own, each setting in place of the one n
// had of its property; the others stay. What n has already costs no frame.
//
// They and the text of the style attribute are one style: on a property both give,
// the one written last wins, and writing the attribute writes all of its text again.
// The style attribute reads back that text alone. style.RevertLayer, written last, gives a
// property back to the sheets. A value its property does not take is dropped, with a
// warning of the Document.
func SetStyled(n *Node, given ...style.Given) {
	rules.SetStyled(n, given...)
}

// BaseStyle gives an element the style it has before the program says anything of it:
// what a control of a kit looks like. It stands over the sets of Defaults and under all
// the rest, so a class, a rule of any sheet and Styled each win over it, whatever their
// weight. Of two on one element the later wins, property by property.
//
// It is a program's base and not a page's rule: a border or a background it gives a field, a
// select or a button leaves the element its own frame (decision 0324).
func BaseStyle(s *style.Style) Arg {
	return baseStyle{style: s}
}

// baseStyle is BaseStyle's Arg, one pointer: a kit gives one to each control it makes, and a
// function would be made for each.
type baseStyle struct{ style *style.Style }

func (b baseStyle) Apply(n *Node) { rules.AddBaseStyle(n, b.style) }
