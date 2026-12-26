package conditions

// Form is what a Condition asks, or how it joins others.
type Form uint8

const (
	// SaidUnknown is a question no form here says.
	SaidUnknown Form = iota
	SaidNot
	SaidAll
	SaidAny
	// SaidWord asks that Feature is Word.
	SaidWord
	// SaidBound asks that Feature stands as Comparison says to Number.
	SaidBound
)

// Said is a Condition taken apart, for a language to write it.
type Said struct {
	Form       Form
	Kids       []Condition
	Feature    *Feature
	Word       string
	Comparison Comparison
	Number     float64
}

// Say takes c apart, one made of the forms a program writes in Go.
func Say(c *Condition) Said {
	switch {
	case c.op == opNot:
		return Said{Form: SaidNot, Kids: c.kids}
	case c.op == opAll:
		return Said{Form: SaidAll, Kids: c.kids}
	case c.op == opAny:
		return Said{Form: SaidAny, Kids: c.kids}
	case c.op == opFeature && c.word != "":
		return Said{Form: SaidWord, Feature: c.feature, Word: c.word}
	case c.op == opFeature && len(c.bounds) == 1 && c.bounds[0].value.unread == nil:
		bound := c.bounds[0]

		return Said{
			Form:       SaidBound,
			Feature:    c.feature,
			Comparison: bound.comparison,
			Number:     bound.value.number,
		}
	default:
		return Said{}
	}
}
