package cascade

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

// The shapes of an svg are styled where a rule of the page may reach one of them, and what the
// rules say is written in its picture (dom.SetShape). An svg that no rule reaches stays closed: its
// shapes have no style, and cost a look at their names alone.

// shapePlaces are the places of computed.ShapeProperties in properties.Order.
//
//nolint:gochecknoglobals // a table, never written
var shapePlaces = func() []int {
	places := make([]int, len(computed.ShapeProperties))
	for i, name := range computed.ShapeProperties {
		places[i] = properties.Index[name]
	}

	return places
}()

// saysOfShapes reports whether r declares something that a picture reads of its shapes.
func saysOfShapes(r *rules.Rule) bool {
	reads := func(name string) bool {
		return name == "animation-name" || slices.Contains(computed.ShapeProperties[:], name)
	}

	return slices.ContainsFunc(r.Declarations(), func(d rules.Declaration) bool {
		if strings.HasPrefix(d.Name(), "--") {
			return false
		}
		if long, several := properties.SetAtOnce(d.Name()); several {
			return slices.ContainsFunc(long, reads)
		}

		return reads(d.Name())
	})
}

// hidBelow reports whether what n holds was left without styles when n was given the style st.
func hidBelow(n *dom.Node, st *computed.Computed) bool { return hidesBelow(n, st) && !isOpen(n) }

// hides reports whether n shows nothing of what it holds, not even in its picture. asks is set where
// what the rules reach in it may have changed: not where n only inherits another value.
func (r *restyler) hides(n *dom.Node, st *computed.Computed, asks bool) bool {
	if !hidesBelow(n, st) {
		return false
	}
	if st.Display == computed.DisplayNone || dom.TagOf(n) != dom.Svg {
		return true
	}
	if !asks {
		return !isOpen(n)
	}

	return !r.reachesShapes(n)
}

// mayReach reports whether what changed above the element visited may reach some of what it holds.
func (r *restyler) mayReach(force, deep bool) bool {
	return force || deep || len(r.reach) > 0 || len(r.named) > 0
}

// tellDrawing tells drew of n, where that is an svg that no other holds: one that is dirty, or styled
// again, or that a change above may reach into.
func (r *restyler) tellDrawing(n *dom.Node, dirty dom.Dirty, styled, reached bool) {
	changed := dirty != 0 || styled || reached
	if changed && r.drawing == 0 && r.drew != nil && dom.TagOf(n) == dom.Svg {
		r.drew(n)
	}
}

// entering notes that what n holds is visited, until what it returns is called.
func (r *restyler) entering(n *dom.Node) func() {
	if dom.TagOf(n) != dom.Svg {
		return func() {}
	}
	r.drawing++

	return func() { r.drawing-- }
}

// isOpen reports whether the shapes of the svg n have styles.
func isOpen(n *dom.Node) bool {
	if dom.TagOf(n) != dom.Svg {
		return false
	}
	for c := range dom.ChildrenOf(n) {
		if dom.DrawnElement(c) {
			return dom.Data(c).Style != nil
		}
	}

	return false
}

// reachesShapes reports whether a rule of the page that says something of shapes can match an
// element under n.
func (r *restyler) reachesShapes(n *dom.Node) bool {
	reaching := r.sayingOfShapes()
	if len(reaching) == 0 {
		return false
	}

	// Most shapes are named by no rule, which is seen without what stands above them.
	return reachesUnder(n, reaching, nil) && (r.m.anc == nil || reachesUnder(n, reaching, r.m.anc))
}

// sayingOfShapes are what the rules of the page that say something of shapes can match, by sheet.
func (r *restyler) sayingOfShapes() []*subjects {
	var saying []*subjects
	for _, s := range r.sheets[min(r.m.defaults, len(r.sheets)):] {
		if shapes := &indexed(s).shapes; shapes.some() {
			saying = append(saying, shapes)
		}
	}

	return saying
}

// reachesUnder reports whether an element under n can be one of reaching, under the ancestors above,
// nil for unknown ones.
func reachesUnder(n *dom.Node, reaching []*subjects, above *ancestors) bool {
	if above != nil {
		above.push(n)
		defer above.pop()
	}
	for c := range dom.ChildrenOf(n) {
		if !dom.DrawnElement(c) {
			continue
		}
		reached := slices.ContainsFunc(reaching, func(s *subjects) bool { return s.holds(c, above) })
		if reached || reachesUnder(c, reaching, above) {
			return true
		}
	}

	return false
}

// shapeSet is what of casc a picture reads and its shape does not say by its own attributes, whose
// declarations are hints.
func shapeSet(casc cascaded, hints []*rules.Declaration) computed.ShapeSet {
	var set computed.ShapeSet
	for i, place := range shapePlaces {
		if d := casc.longhands[place]; d != nil && !slices.Contains(hints, d) {
			set |= 1 << i
		}
	}

	return set
}

// sayOf has the picture that the shape n is in say text of it, for the properties of set, and has its
// svg painted again where that is another than it was.
func (r *restyler) sayOf(n *dom.Node, set computed.ShapeSet, text string) {
	if !dom.SetShape(n, set, text) || r.redrawn == nil {
		return
	}
	if svg := dom.DrawnBy(n); svg != nil {
		r.redrawn(svg)
	}
}

// drawShapes writes in their pictures the shapes whose animations set what only paint reads, which
// their styles do not have.
func (t *Transitions) drawShapes() {
	for n := range t.anims {
		data := dom.Data(n)
		if data.Shown == nil || !dom.IsShape(n) {
			continue
		}

		said := dom.SaidOfShape(n)
		set := said
		for i, place := range shapePlaces {
			if t.animated(n, place) {
				set |= 1 << i
			}
		}
		if dom.SetShape(n, said, computed.ShapeText(data.Shown, set)) {
			t.repaint(dom.DrawnBy(n))
		}
	}
}

// repaint tells the Document that n shows something else, of its style and size as they were.
func (t *Transitions) repaint(n *dom.Node) {
	if t.watcher != nil {
		t.watcher(n)
	}
}
