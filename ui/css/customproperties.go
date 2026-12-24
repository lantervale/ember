package css

import (
	"sync"

	"github.com/lantervale/ember/internal/computed"
)

// How the language works out the custom properties an element declares. The
// engine does the rest (ctx.customs): what the element starts from, what it
// shares with others, what its animations set, and when its font is known.

// forgetCustoms has the reader hold no custom property of its own: each is read
// from what the element settled on.
func (r reader) forgetCustoms() {
	r.vars, r.raw, r.cyclic = nil, nil, nil
}

// declaredCustoms are the custom properties of an element that sets decls over
// inherited, those font reads worked out first (unitCycles).
func (r reader) declaredCustoms(
	decls []*Declaration,
	font fontDeclarations,
	inherited computed.Customs,
) computed.Customs {
	r.raw = make(map[string]*Declaration, len(decls))
	for _, d := range decls {
		r.raw[d.Name()] = d
	}
	r.vars = map[string][]Component{}
	r.resolving = map[string]bool{}
	r.stack = r.stack[:0]
	r.unitCycles(font)

	own := inherited.Edit(len(decls))
	for name, d := range r.raw {
		v, ok := r.lookup(name)
		if !ok {
			own.Unset(name)
			continue
		}
		own.Set(name, computed.Custom{Value: customValue(d, v), Tainted: anyTainted(v)})
	}

	return own.Customs()
}

// overrideCustom has the reader read o, which an animation sets, in place of what
// the element declares.
func (r reader) overrideCustom(o override) {
	if r.vars == nil {
		return
	}
	if o.unset {
		r.vars[o.custom] = nil
		return
	}
	r.vars[o.custom] = taintOf(parsedVar(customValueText(o.value)), o.tainted)
}

// lookup is the custom property name on the element, worked out the first time
// it is asked for; false where it is not set, or in a cycle.
func (r reader) lookup(name string) ([]Component, bool) {
	if v, ok := r.vars[name]; ok {
		return v, v != nil
	}
	d, own := r.raw[name]
	if !own {
		if custom, ok := r.on.settledCustom(name); ok {
			return taintOf(parsedVar(customValueText(custom.Value)), custom.Tainted), true
		}
		return nil, false
	}
	if r.resolving[name] {
		r.cycle(name)
		return nil, false
	}
	r.resolving[name] = true
	r.stack = append(r.stack, name)
	prop, calls, at := r.randomProp, r.calls, r.randomAt
	r.randomProp, r.calls, r.randomAt = name, 0, 0
	v, ok := r.substitute(sourceOf(d).value)
	r.randomProp, r.calls, r.randomAt = prop, calls, at
	registered := r.on.registration(name)
	if ok && registered != nil && len(r.stack) > 1 {
		r.unitCycle(v)
	}
	r.stack = r.stack[:len(r.stack)-1]
	r.resolving[name] = false
	if r.cyclic[name] {
		v, ok = nil, false
	}
	if registered != nil {
		var text string
		var taint bool
		if ok {
			v = percentLiterals(r.elementMath(v, name), false)
		}
		text, ok, taint = r.registered(registered, v, ok)
		v = nil
		if ok {
			v = taintOf(parsedVar(text), taint)
		}
	} else if !ok || globalKeyword(v) != "" {
		v, ok = r.customKeyword(name, v, ok)
	}
	r.vars[name] = v
	return v, ok
}

// customKeyword handles inherit, initial and unset on a custom property,
// and an invalid value, which is the guaranteed-invalid value.
func (r reader) customKeyword(name string, v []Component, ok bool) ([]Component, bool) {
	if !ok || globalKeyword(v) == kwInitial {
		return nil, false
	}
	if custom, has := r.on.parentCustom(name); has {
		return taintOf(parsedVar(customValueText(custom.Value)), custom.Tainted), true
	}
	return nil, false
}

// customValue is the computed value css keeps of v, the value of the
// custom property d declares: its text. When v is d's value as written
// (no var() to substitute, no registration), it is worked out once and
// kept on d, which every element matched by the rule reads.
func customValue(d *Declaration, v []Component) any {
	src := sourceOf(d)
	asWritten := len(v) > 0 && len(src.value) == len(v) && &v[0] == &src.value[0]
	if !asWritten {
		return join(v)
	}
	if !src.hasComputed {
		src.computed, src.hasComputed = join(v), true
	}
	return src.computed
}

// parsedVar is an inherited custom property's text as components. The
// same few texts come back for every element, so they are parsed once;
// the components are shared and never changed.
func parsedVar(text string) []Component {
	varsMu.Lock()
	defer varsMu.Unlock()
	if v, ok := varsParsed[text]; ok {
		return v
	}
	v := componentsOf(text)
	if len(varsParsed) >= maxParsedVars {
		clear(varsParsed)
	}
	varsParsed[text] = v
	return v
}

// maxParsedVars bounds parsedVar's cache, which a page writing ever new
// values into style attributes would otherwise grow.
const maxParsedVars = 4096

//nolint:gochecknoglobals // the var() parse cache every Document shares
var (
	varsMu     sync.Mutex
	varsParsed = map[string][]Component{}
)
