package css

import "reflect"

//nolint:gochecknoglobals // sizes of the language's own records
var (
	keptSize      = int(reflect.TypeFor[source]().Size())
	componentSize = int(reflect.TypeFor[Component]().Size())
)

// Weight is about how many bytes the text a sheet keeps is, and what it is written back from.
func (t *sheetText) Weight() int {
	held := len(t.src) + len(t.rule) + len(t.written)
	for _, n := range t.nests {
		held += len(n.cssom)
	}
	for _, sheet := range t.joined {
		held += sheet.Weight()
	}

	return held
}

// Weight is about how many bytes the language keeps of a value: its place in the text, or
// its tokens.
func (s *source) Weight() int { return keptSize + componentsWeight(s.tokens) }

func componentsWeight(components []Component) int {
	held := cap(components) * componentSize
	for i := range components {
		held += componentsWeight(components[i].Args)
	}

	return held
}
