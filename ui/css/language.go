package css

import "reflect"

// language is the language's half of a longhand described (decision 0299,
// step 6 of ember#867): read turns the components of a declaration into its
// specified value, with nothing of the element, and write turns that value
// back into the text a declaration says it by, "" for one it cannot say, nil
// for a longhand whose values are written by their type (valueDeclared). The
// engine's half, described, resolves and stores what read gives; the two
// meet in the table under the longhand's name (described.prop).
type language[Specified any] struct {
	read  func(v []Component) (Specified, bool)
	write func(s Specified) string
}

// reads is the language of a longhand whose values read reads, written by
// their type.
func reads[Specified any](read func(v []Component) (Specified, bool)) language[Specified] {
	return language[Specified]{read: read}
}

// writtenAs is l with write for the text of its values.
func (l language[Specified]) writtenAs(write func(s Specified) string) language[Specified] {
	l.write = write

	return l
}

// readAny is read behind an interface, as the table holds it.
func (l language[Specified]) readAny() func(v []Component) (any, bool) {
	return func(v []Component) (any, bool) {
		return l.read(v)
	}
}

// writeAny is write behind an interface, as the table holds it: a value's
// text kept only when read gives the same value of it, since a value with
// no text is an error for its caller, and a wrong one would go unseen.
func (l language[Specified]) writeAny() func(specified any) string {
	write := l.write
	if write == nil {
		write = func(s Specified) string { return valueDeclared(s) }
	}

	return func(specified any) string {
		value, ours := specified.(Specified)
		if !ours {
			return ""
		}

		text := write(value)
		if text == "" {
			return ""
		}

		again, ok := l.read(items(componentsOf(text)))
		if !ok || !reflect.DeepEqual(again, value) {
			return ""
		}

		return text
	}
}

// late is the late value of a declaration of the longhand name whose value v
// is read through variables, made at parse and read with l's read on the
// element (late.go).
func (l language[Specified]) late(name string, v []Component) any {
	return lateOf(name, v, l.read)
}

// one reads a value of one component with read; a value of none reads as
// nothing.
func one[Specified any](read func(c Component) (Specified, bool)) func(v []Component) (Specified, bool) {
	return func(v []Component) (Specified, bool) {
		if len(v) == 0 {
			var none Specified
			return none, false
		}

		return read(v[0])
	}
}
