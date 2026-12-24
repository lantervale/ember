package ui

import (
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

// Styled gives an element settings of its own where it is made, as its style
// attribute does with text: over every rule of a sheet, but for an important one.
// SetStyled changes them while the element shows.
func Styled(settings ...style.Setting) Arg {
	return option(func(n *Node) {
		SetStyled(n, settings...)
	})
}

// SetStyled gives n settings of its own, each in place of the one n had of its
// property; the others stay. Settings n has already cost no frame.
//
// They and the text of the style attribute are one style: on a property both give,
// the one written last wins, and writing the attribute writes all of its text again.
// Node.Style reads back that text alone. style.RevertLayer, written last, gives a
// property back to the sheets. A value its property does not take is dropped, with a
// warning of the Document.
func SetStyled(n *Node, settings ...style.Setting) {
	rules.SetStyled(n, settings...)
}
