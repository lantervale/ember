package rules

import (
	"reflect"

	"github.com/lantervale/ember/internal/selectors"
)

// Weighed is what a language keeps of a sheet or of a value that can say its weight.
type Weighed interface {
	// Weight is about how many bytes it holds.
	Weight() int
}

//nolint:gochecknoglobals // sizes of the engine's own records
var (
	ruleSize        = sizeOf[SheetRule]()
	declarationSize = sizeOf[Declaration]()
	selectorSize    = sizeOf[selectors.Selector]()
	keyframeSize    = sizeOf[Keyframe]()
)

func sizeOf[T any]() int { return int(reflect.TypeFor[T]().Size()) }

const (
	// mapSize is what a small map is before it holds anything, and slotSize what each
	// longhand of a shorthand takes in one.
	mapSize, slotSize = 48, 40
	// lateSize is about what a value each element settles keeps to do it.
	lateSize = 300
	// filedSize is about what the index adds for each selector (Sheet.Index).
	filedSize = 120
	// spare is the part more a record takes in memory than its size, one in so many: the
	// allocator rounds up.
	spare = 8
)

// Weight is about how many bytes s holds, its index with it, whether it is made yet or not:
// what a cache of sheets counts. It reads the size of each record and not all they point
// to, so it costs little beside reading the sheet.
func (s *Sheet) Weight() int {
	held := cap(s.Rules)*ruleSize + weightOf(s.Source)
	for i := range s.Rules {
		rule := &s.Rules[i]
		held += cap(rule.Selectors()) * (selectorSize + filedSize)
		for _, selector := range rule.Selectors() {
			held += selector.Weight()
		}
		held += declarationsWeight(rule.Declarations())
	}
	for i := range s.Keyframes {
		frames := s.Keyframes[i].Frames()
		held += cap(frames) * keyframeSize
		for j := range frames {
			held += declarationsWeight(frames[j].Declarations())
		}
	}

	return held + held/spare
}

func declarationsWeight(declarations []Declaration) int {
	held := cap(declarations) * declarationSize
	for i := range declarations {
		held += declarations[i].weight()
	}

	return held
}

// weight is what d holds beside itself.
func (d *Declaration) weight() int {
	held := weightOf(d.parts.Source) + shallow(d.parts.Specified)
	if d.parts.Late != nil {
		held += lateSize
	}
	if d.parts.Longhands != nil {
		held += mapSize
	}
	for _, value := range d.parts.Longhands {
		held += slotSize + shallow(value)
	}

	return held
}

// weightOf is the weight kept says it has, 0 for one that says none.
func weightOf(kept any) int {
	weighed, says := kept.(Weighed)
	if !says {
		return 0
	}

	return weighed.Weight()
}

// shallow is the size of value itself, without what it points to.
func shallow(value any) int {
	if value == nil {
		return 0
	}

	return int(reflect.TypeOf(value).Size())
}
