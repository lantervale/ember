package selectors

import "reflect"

//nolint:gochecknoglobals // sizes of the engine's own records
var (
	compoundSize   = sizeOf[Compound]()
	selectorSize   = sizeOf[Selector]()
	attributeSize  = sizeOf[Attribute]()
	pseudoSize     = sizeOf[PseudoClass]()
	stringSize     = sizeOf[string]()
	combinatorSize = sizeOf[Combinator]()
)

func sizeOf[T any]() int { return int(reflect.TypeFor[T]().Size()) }

// Weight is about how many bytes s holds beside itself. Its names are left out: they are
// parts of the text it was read from.
func (s Selector) Weight() int {
	held := cap(s.compounds)*compoundSize + cap(s.combinators)*combinatorSize
	for i := range s.compounds {
		held += s.compounds[i].holds()
	}

	return held
}

func (c *Compound) holds() int {
	held := len(c.written) + (cap(c.ids)+cap(c.classes))*stringSize
	held += cap(c.attributes)*attributeSize + cap(c.pseudos)*pseudoSize
	for _, p := range c.pseudos {
		held += cap(p.sels) * selectorSize
		for _, given := range p.sels {
			held += given.Weight()
		}
	}

	return held
}
