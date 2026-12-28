package css

import "reflect"

// languageProp is the language's half of a longhand, as the table holds it: how
// the tokens of a declaration read, and how a value is written back. It names
// nothing of the element.
type languageProp struct {
	// read is the specified value v reads as, behind an interface, and whether
	// it read.
	read func(v []Component) (any, bool)
	// write is a specified value as a declaration says it, "" for one with no
	// text; nil for a longhand that writes none.
	write func(specified any) string
	// naming is write for a value that names a variable of Go.
	naming func(specified any) string
	// late is the late value of a declaration read through variables, made at
	// parse (late.go); written is the name in the declaration, a logical one's
	// too.
	late func(name, written string, v []Component) any
	// moving is a computed value (engineProp.value) as getComputedStyle writes
	// it while the longhand moves; "" for one it cannot write.
	moving func(value any) string
}

// prop is l as the table holds it.
func (l language[Specified]) prop() languageProp {
	return languageProp{
		read:   l.readAny(),
		write:  l.writeAny(),
		naming: l.namingAny(),
		late:   l.lateAny,
		moving: l.movingAny(),
	}
}

// lateAny makes the late value of v, read through variables, for the longhand
// name, which the declaration names as written.
func (l language[Specified]) lateAny(name, written string, v []Component) any {
	return lateOf(name, written, v, l.read)
}

// movingAny is moving, or the writer of the value's type where l has none
// (movingByType).
func (l language[Specified]) movingAny() func(value any) string {
	if l.moving != nil {
		return l.moving
	}

	return func(value any) string {
		write := movingByType[reflect.TypeOf(value)]
		if write == nil {
			return ""
		}

		return write(value)
	}
}
