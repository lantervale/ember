package rules

import (
	"reflect"
	"slices"

	"github.com/lantervale/ember/internal/dom"
)

// Styled is the declarations n alone is given typed, in the order they were
// written: those before the text of its style attribute, then those after it.
// They have the rank of the attribute; read them, never write them.
func Styled(n *dom.Node) ([]*Declaration, []*Declaration) {
	list := styledList(n)
	at := dom.Data(n).BeforeText()

	return list[:at], list[at:]
}

// SetStyled gives n the settings, each in place of the one n had of its
// property; the others stay where they are. Written last, they win over the
// text of the style attribute. Settings n has already written after that text
// change nothing.
func SetStyled(n *dom.Node, settings ...Setting) {
	given := declarationsOf(settings)
	before, after := Styled(n)
	if holdsAll(after, given) {
		return
	}

	before, after = slices.Clone(before), slices.Clone(after)
	for _, d := range given {
		before = without(before, d.WrittenName())
		after = append(without(after, d.WrittenName()), d)
	}

	restyle(n, before, after)
}

// Unstyle takes off n the typed declaration of the property name.
func Unstyle(n *dom.Node, name string) {
	before, after := Styled(n)
	keptBefore := without(slices.Clone(before), name)
	keptAfter := without(slices.Clone(after), name)
	if len(keptBefore) == len(before) && len(keptAfter) == len(after) {
		return
	}

	restyle(n, keptBefore, keptAfter)
}

func styledList(n *dom.Node) []*Declaration {
	list, _ := dom.Data(n).Styled().([]*Declaration)

	return list
}

func restyle(n *dom.Node, before, after []*Declaration) {
	list := slices.Concat(before, after)
	if len(list) == 0 {
		n.SetStyled(nil, 0, 0)

		return
	}

	n.SetStyled(list, len(list), len(before))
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
