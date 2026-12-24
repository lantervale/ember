package css

import (
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

// readBack is an element whose declarations are read back as the tokens of their
// values: the inspector writes them, and a try tactic turns them. No style is
// computed from it.
type readBack struct {
	elementRead
	// expanded are the longhands each shorthand's text gave on the element, by the
	// shorthand; nil for one whose value is invalid.
	expanded map[*Declaration]map[string][]Component
}

func readBackOn(on elementRead) *readBack {
	return &readBack{elementRead: on}
}

// valueOf is the value d gives the longhand name, its var()s substituted;
// false when they leave none.
func (x *readBack) valueOf(name string, d *Declaration) ([]Component, bool) {
	if d.Source() == nil {
		return x.valueInGo(name, d)
	}

	key := x.longhandOf(name, d)
	src := sourceOf(d)
	switch {
	case src.longhands != nil:
		return src.longhands[key], true
	case d.Name() != key:
		long := x.expandedOf(d)
		return long[key], long != nil
	case src.vals != nil:
		return src.vals, true
	default:
		return x.substituted(name, d)
	}
}

// substituted is the value of d, whose own property is name or a shorthand of it,
// with its functions replaced; an attr() of a name alone stays in content, which
// says it as a string.
func (x *readBack) substituted(name string, d *Declaration) ([]Component, bool) {
	r := readerOn(x.answers)
	r.inContent = name == kwContent
	v, ok := r.substituteKeyed(d.WrittenName(), sourceOf(d).value)
	if !ok || urlTainted(v, false) {
		return nil, false
	}

	return r.elementMath(v, name), true
}

// expandedOf is the shorthand d's value by longhand once its functions are
// replaced, nil when the value is invalid; kept for the element (expanded).
func (x *readBack) expandedOf(d *Declaration) map[string][]Component {
	if long, done := x.expanded[d]; done {
		return long
	}

	var long map[string][]Component
	v, ok := x.substituted(d.Name(), d)
	if ok {
		long, _ = expand(d.Name(), items(v))
	}
	if x.expanded == nil {
		x.expanded = map[*Declaration]map[string][]Component{}
	}
	x.expanded[d] = long

	return long
}

// valueInGo is valueOf for a declaration written in Go: the tokens its value is
// written as, a late one's once the element settled it.
func (x *readBack) valueInGo(name string, d *Declaration) ([]Component, bool) {
	late := d.Late()
	if late == nil {
		value := writtenValue(d)

		return value, len(value) > 0
	}

	settled := x.settledLate(name, d, late)
	if !settled.ok {
		return nil, false
	}
	text := settled.keyword.String()
	if settled.keyword == rules.NoKeyword {
		text = specifiedInGo(d.Name(), settled.specified)
	}

	return componentsOf(text), text != ""
}

// fromStyle is the value v gives the longhand name, written from the
// style it computes to, or as declared where its writer cannot write it.
func (x *readBack) fromStyle(name string, v []Component) string {
	x.placeRead(name, v)
	write := movingText[name]
	text := write(x.style())
	if text == "" {
		return x.written(v)
	}
	return text
}

// placeRead computes the longhand name from the tokens of a value, for one
// read on each element: it takes what they read as whether they read or not,
// since the grammar's check keeps a value that reads as nothing from the table.
func (x *readBack) placeRead(name string, v []Component) {
	specified, _ := longhandLanguages[properties.Index[name]].read(v)
	x.place(name, specified)
}
