package ui

import (
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/styletext"
	"github.com/lantervale/ember/ui/css"
)

// wrappingStyle is the text styles e shows its text in, as the language
// writes them round what a copy wraps (styletext.Language.WrappingStyle):
// e's computed style and the background of the nearest element that has
// one, e included.
func (d *Document) wrappingStyle(e *Node) any {
	st := dom.Data(e).Style
	if st == nil {
		return nil
	}
	var background color.Color
	for a := e; a != nil; a = a.Parent() {
		if as := dom.Data(a).Style; as != nil && as.Background.A > 0 {
			background = as.Background
			break
		}
	}

	return styletext.Current().WrappingStyle(st, background)
}

// copied is e as the language writes its style attribute for a copy:
// its computed style, what its rules and style attribute declare and,
// where e wraps, what its parent's do (each a cascade off the frame).
func (d *Document) copied(e *Node, wrapping any, wraps, keepFloat bool) styletext.Copied {
	c := styletext.Copied{
		Element:   e,
		Style:     dom.Data(e).Style,
		Own:       d.declared(e),
		Wrapping:  wrapping,
		Wraps:     wraps,
		KeepFloat: keepFloat,
	}
	if wraps {
		c.Parent = d.declared(e.Parent())
	}

	return c
}

// declared is what n's rules and style attribute declare, none for no
// element.
func (d *Document) declared(n *Node) styletext.Declared {
	if n == nil {
		return styletext.Declared{}
	}
	rules, inline := d.trans.Declared(n)

	return styletext.Declared{Rules: declarationsOf(rules), Inline: declarationsOf(inline)}
}

func declarationsOf(list []css.Declared) []styletext.Declaration {
	out := make([]styletext.Declaration, len(list))
	for i, x := range list {
		out[i] = styletext.Declaration{Name: x.Name, Value: x.Value, Important: x.Important, Percent: x.Percent}
	}

	return out
}
