package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/selectors"
)

// subjects are what the subjects of some selectors can be: any element, or one of those
// ids, classes, attributes and types, each with the names their selectors need above it.
// An element none of them names matches none of the selectors, nor does one that has not
// those names above it.
type subjects struct {
	any                        *needed
	ids, classes, attrs, names map[string]*needed
	tags                       map[dom.Tag]*needed
}

// needed are the names some selectors need of their subject's ancestors, a list a
// selector (ancestorHashes): one of the lists is enough. nothing is set once one of the
// selectors needs none.
type needed struct {
	nothing bool
	lists   [][]uint32
}

// neededCap is how many lists an element is held against: past it, asking them costs
// more than it spares, and the selectors count as needing nothing.
const neededCap = 32

func (o *needed) add(names []uint32) {
	if o.nothing {
		return
	}
	if len(names) == 0 || len(o.lists) == neededCap {
		o.nothing, o.lists = true, nil
		return
	}

	known := slices.ContainsFunc(o.lists, func(list []uint32) bool { return slices.Equal(list, names) })
	if !known {
		o.lists = append(o.lists, names)
	}
}

// above reports whether some of the selectors may have all it needs in the ancestors
// above, nil for unknown ones, which may have anything. A nil needed is no selector.
func (o *needed) above(above *ancestors) bool {
	if o == nil {
		return false
	}

	return o.nothing || above == nil || slices.ContainsFunc(o.lists, above.mayHave)
}

// need has the selectors of set's key need names too.
func need[K comparable](set *map[K]*needed, key K, names []uint32) {
	if *set == nil {
		*set = map[K]*needed{}
	}
	if (*set)[key] == nil {
		(*set)[key] = &needed{}
	}
	(*set)[key].add(names)
}

// add has s hold what c can be, the subject of a selector that needs names above it: one
// of its ids, else one of its classes, else its type, else an element with its first
// attribute (an id or a class the attribute names whole standing for that id or class),
// else what the subjects of an :is() or a :where() of it can each be; any element when it
// names none of those, or stands for the rule round it (&).
func (s *subjects) add(c *selectors.Compound, names []uint32) {
	switch {
	case s.any != nil && s.any.nothing:
	case selectors.Nests(c):
		s.addAny(names)
	case len(c.IDs()) > 0:
		need(&s.ids, c.IDs()[0], names)
	case len(c.Classes()) > 0:
		need(&s.classes, c.Classes()[0], names)
	case selectors.TagOf(c) == dom.Unknown:
		need(&s.names, c.Type(), names)
	case selectors.TagOf(c) != dom.TextTag:
		need(&s.tags, selectors.TagOf(c), names)
	case len(c.Attributes()) > 0 && selectors.IsEverywhere(c.Attributes()[0]):
		s.addAny(names)
	case len(c.Attributes()) > 0 && namesID(c.Attributes()[0]):
		need(&s.ids, c.Attributes()[0].Value(), names)
	case len(c.Attributes()) > 0 && namesClass(c.Attributes()[0]):
		need(&s.classes, c.Attributes()[0].Value(), names)
	case len(c.Attributes()) > 0 && c.Attributes()[0].Name() != attrClass && c.Attributes()[0].Name() != attrID:
		need(&s.attrs, c.Attributes()[0].Name(), names)
	case s.addAlternatives(c, names):
	default:
		s.addAny(names)
	}
}

func (s *subjects) addAny(names []uint32) {
	if s.any == nil {
		s.any = &needed{}
	}
	s.any.add(names)
}

// namesID reports whether a is [id=value] as written: the element of that
// id, as #value names it.
func namesID(a selectors.Attribute) bool {
	return a.Name() == attrID && a.Comparison() == selectors.Equals && a.Case() != selectors.CaseInsensitive
}

// namesClass reports whether a is [class~=value] as written: the elements
// of that class, as .value names them.
func namesClass(a selectors.Attribute) bool {
	return a.Name() == attrClass && a.Comparison() == selectors.Word && a.Case() != selectors.CaseInsensitive
}

// addAlternatives has s hold what the subjects of an :is() or a :where() of c can be,
// when each of them names something, and reports whether one did.
func (s *subjects) addAlternatives(c *selectors.Compound, names []uint32) bool {
	for i := range selectors.PseudoClasses(c) {
		p := &selectors.PseudoClasses(c)[i]
		if p.Kind() != selectors.KindIs && p.Kind() != selectors.KindWhere {
			continue
		}
		alternatives := &subjects{}
		for _, sel := range p.Selectors() {
			alternatives.add(selectors.SubjectCompound(sel), names)
		}
		if alternatives.any != nil {
			continue
		}
		s.merge(alternatives, names)

		return true
	}

	return false
}

// merge has s hold what o holds, whose selectors all need names.
func (s *subjects) merge(o *subjects, names []uint32) {
	for k := range o.ids {
		need(&s.ids, k, names)
	}
	for k := range o.classes {
		need(&s.classes, k, names)
	}
	for k := range o.attrs {
		need(&s.attrs, k, names)
	}
	for k := range o.names {
		need(&s.names, k, names)
	}
	for k := range o.tags {
		need(&s.tags, k, names)
	}
}

// some reports whether s holds anything: an element can be one of the subjects.
func (s *subjects) some() bool {
	return s.any != nil || len(s.ids) > 0 || len(s.classes) > 0 || len(s.attrs) > 0 || len(s.tags) > 0 ||
		len(s.names) > 0
}

// holds reports whether e, under the ancestors above, nil for unknown ones, can be one of
// the subjects.
func (s *subjects) holds(e *dom.Node, above *ancestors) bool {
	if s.any.above(above) || s.ids[e.ID()].above(above) || s.tags[dom.TagOf(e)].above(above) {
		return true
	}
	if dom.TagOf(e) == dom.Unknown {
		if named, foreign := dom.TagByName(e); foreign && s.tags[named].above(above) {
			return true
		}
		if s.names[selectors.ASCIILower(e.TagName())].above(above) {
			return true
		}
	}
	for name, needs := range s.attrs {
		if _, has := dom.SheetAttr(e, name); has && needs.above(above) {
			return true
		}
	}

	return slices.ContainsFunc(dom.ClassesOf(e), func(c dom.Class) bool { return s.classes[c.Name].above(above) })
}
