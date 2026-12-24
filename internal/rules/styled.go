package rules

import (
	"reflect"
	"slices"

	"github.com/lantervale/ember/internal/dom"
)

// Styled is the declarations n alone is given typed, in the order they apply.
// They have the rank of its style attribute; read them, never write them.
func Styled(n *dom.Node) []*Declaration {
	list, _ := dom.Data(n).Styled.([]*Declaration)

	return list
}

// SetStyled gives n the settings, each in place of the one n had of its
// property; the others stay. Given last, they win over the text of the style
// attribute. Settings n has already change nothing.
func SetStyled(n *dom.Node, settings ...Setting) {
	given := declarationsOf(settings)
	if !dom.Data(n).TextLast && holdsAll(Styled(n), given) {
		return
	}

	list := slices.Clone(Styled(n))
	for _, d := range given {
		list = append(without(list, d.WrittenName()), d)
	}

	n.SetStyled(list)
}

// Unstyle takes off n the typed declaration of the property name.
func Unstyle(n *dom.Node, name string) {
	list := Styled(n)
	kept := without(slices.Clone(list), name)
	if len(kept) == len(list) {
		return
	}

	textLast := dom.Data(n).TextLast
	if len(kept) == 0 {
		n.SetStyled(nil)
	} else {
		n.SetStyled(kept)
	}
	dom.Data(n).TextLast = textLast
}

func declarationsOf(settings []Setting) []*Declaration {
	var out []*Declaration
	for _, s := range settings {
		for _, d := range s.Settings() {
			out = append(out, &d)
		}
	}

	return out
}

func without(list []*Declaration, name string) []*Declaration {
	return slices.DeleteFunc(list, func(d *Declaration) bool { return d.WrittenName() == name })
}

func holdsAll(list, given []*Declaration) bool {
	for _, d := range given {
		held := slices.ContainsFunc(list, func(h *Declaration) bool { return reflect.DeepEqual(h, d) })
		if !held {
			return false
		}
	}

	return true
}
