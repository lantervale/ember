package conditions

// Unread is a value a condition holds and cannot open: a length in units its
// subject measures, or values of custom properties compared. Who wrote it into
// the condition reads it back, as the subject's Reader.
type Unread any

// Reader works out, for one subject, what a condition holds Unread.
type Reader interface {
	// Number is v in the unit of the feature it is compared with.
	Number(v Unread) float64
	// Compare reports whether the comparison v holds.
	Compare(v Unread) bool
}

// Value is what a feature is compared with, in the feature's own unit.
type Value struct {
	number   float64
	unread   Unread
	viewport bool
}

// Number is the value n.
func Number(n float64) Value { return Value{number: n} }

// Measured is a value the subject's Reader works out, viewport set when it is
// in a unit the viewport measures.
func Measured(v Unread, viewport bool) Value {
	return Value{unread: v, viewport: viewport}
}

func (v Value) at(s *Subject) float64 {
	if v.unread != nil {
		return s.reader.Number(v.unread)
	}

	return v.number
}

// Comparison is how a feature stands to a Value.
type Comparison uint8

const (
	Equal Comparison = iota
	Less
	LessOrEqual
	Greater
	GreaterOrEqual
)

// Bound is one side of a range: the feature compared with a value.
type Bound struct {
	comparison Comparison
	value      Value
}

// NewBound is a feature standing to v as c says.
func NewBound(c Comparison, v Value) Bound {
	return Bound{comparison: c, value: v}
}

func (b Bound) holds(is float64, s *Subject) bool {
	v := b.value.at(s)

	switch b.comparison {
	case Less:
		return is < v
	case LessOrEqual:
		return is <= v
	case Greater:
		return is > v
	case GreaterOrEqual:
		return is >= v
	case Equal:
	}

	return is == v
}
