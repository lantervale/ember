package css

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
)

// unitCycles resolves the custom properties the element's font-size and
// line-height read before the rest, as Chrome does, so that a registered
// one reading a unit of the font, or lh, in what reads it is found in a
// cycle with it.
func (r reader) unitCycles(font cascade.FontDeclarations) {
	r.readUnder(computed.PropFontSize, font.Size)
	r.readUnder(computed.PropLineHeight, font.LineHeight)
}

// readUnder resolves what d, the declaration the longhand name wins by, reads,
// with name among the properties being resolved.
func (r reader) readUnder(name string, d *Declaration) {
	if d == nil || !sourceOf(d).substituted() && len(d.Variables()) == 0 {
		return
	}
	r.stack = append(r.stack, name)
	for _, read := range d.Variables() {
		for v := range read.Chain() {
			r.lookup(v.Name())
		}
	}
	r.substitute(sourceOf(d).tokens)
	r.stack = r.stack[:len(r.stack)-1]
}

// unitCycle finds the cycle a registered custom property of value v
// makes with font-size when v reads a unit of the font, and with
// line-height when it reads lh, should that property be resolving it.
func (r reader) unitCycle(v []Component) {
	font, line := fontUnitsIn(v, r.on.IsRoot())
	if font {
		r.cycle(computed.PropFontSize)
	}
	if line {
		r.cycle(computed.PropLineHeight)
	}
}

// cycle marks name and every property resolving above it as in a cycle
// when name is resolving.
func (r reader) cycle(name string) {
	i := slices.Index(r.stack, name)
	if i < 0 {
		return
	}
	if r.cyclic == nil {
		r.cyclic = map[string]bool{}
	}
	for _, n := range r.stack[i:] {
		r.cyclic[n] = true
	}
}

// readFont notes what v reads of the element's font, for fontFirst.
func (r reader) readFont(v []Component) {
	font, line := fontUnitsIn(v, r.on.IsRoot())
	r.fontRead = r.fontRead || font
	r.lineRead = r.lineRead || line
}

// fontUnitsIn reports whether v has a unit of the element's font, lh
// among them, and whether it has lh; on the root the root's units count
// too, its font being theirs.
func fontUnitsIn(v []Component, root bool) (bool, bool) {
	font, line := false, false
	for _, c := range v {
		if c.Kind == Dimension {
			u := strings.ToLower(c.Unit)
			r, ok := relativeUnits[u]
			switch {
			case u == "em" || root && u == unitRem:
				font = true
			case ok && 1<<r&fontUnits != 0 && (r < unitRex || root):
				font = true
				line = line || r == unitLh
			}
		}
		if f, l := fontUnitsIn(c.Args, root); f {
			font, line = true, line || l
		}
	}
	return font, line
}
