package css

import "github.com/lantervale/ember/internal/rules"

// valueOf is the value d gives the longhand name, its var()s substituted;
// false when they leave none.
func (x *ctx) valueOf(name string, d *Declaration) ([]Component, bool) {
	if d.Source() == nil {
		return x.valueInGo(name, d)
	}

	key := x.keyOf(name, d)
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
		x.reading.inContent = name == kwContent
		v, ok, _ := x.substituted(d)
		x.reading.inContent = false
		if urlTainted(v, false) {
			return nil, false
		}
		return x.reader().elementMath(v, name), ok
	}
}

// valueInGo is valueOf for a declaration written in Go: the tokens its value is
// written as, a late one's once the element settled it.
func (x *ctx) valueInGo(name string, d *Declaration) ([]Component, bool) {
	late := d.Late()
	if late == nil {
		value := writtenValue(d)

		return value, len(value) > 0
	}

	settled := x.settledFor(&longhands[orderIndex[name]], d, late)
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
func (x *ctx) fromStyle(name string, v []Component) string {
	i := orderIndex[name]
	x.placeRead(&longhands[i], v)
	write := movingText[name]
	text := write(x.c)
	if text == "" {
		return x.written(v)
	}
	return text
}

// placeRead computes l from the tokens of a value, for one
// read on each element: it takes what they read as whether they read or not,
// since the grammar's check keeps a value that reads as nothing from the table.
func (x *ctx) placeRead(l *longhand, v []Component) {
	specified, _ := longhandLanguages[l.at].read(v)
	l.prop.place(x, specified)
}
