package css

import (
	"sync"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
)

// How the language works out the custom properties an element declares. The
// engine does the rest (ctx.customs): what the element starts from, what it
// shares with others, what its animations set, and when its font is known.

// languageCustoms works out custom properties from their tokens.
type languageCustoms struct{}

//nolint:gochecknoinits // the language plugs itself in
func init() { cascade.CustomsWorkerPlug = languageCustoms{} }

func (languageCustoms) Declared(
	on cascade.Answers,
	decls []*Declaration,
	font cascade.FontDeclarations,
	inherited computed.Customs,
) (computed.Customs, cascade.FontReads, computed.Refusal) {
	return declaredCustoms(on, decls, font, inherited)
}

// declaredCustoms are the custom properties of an element that sets decls over
// inherited, those font reads worked out first (unitCycles), and what they said
// of its font, and why a registered one has not its value.
func declaredCustoms(
	on cascade.Answers,
	decls []*Declaration,
	font cascade.FontDeclarations,
	inherited computed.Customs,
) (computed.Customs, cascade.FontReads, computed.Refusal) {
	r := readerOn(on)
	r.raw = make(map[string]*Declaration, len(decls))
	for _, d := range decls {
		r.raw[d.Name()] = d
	}
	r.vars = map[string][]Component{}
	r.resolving = map[string]bool{}
	r.unitCycles(font)

	own := inherited.Edit(len(decls))
	for _, d := range decls {
		name := d.Name()
		v, ok := r.lookup(name)
		d = r.raw[name]
		if givenInGo(d) != nil {
			r.setGiven(&own, name)
			continue
		}
		if !ok {
			own.Unset(name)
			continue
		}
		own.Set(name, computed.Custom{Value: r.ownValue(d, v), Tainted: anyTainted(v)})
	}

	reads := cascade.FontReads{
		Size:      r.fontRead,
		Line:      r.lineRead,
		SizeCycle: r.cyclic[computed.PropFontSize],
		LineCycle: r.cyclic[computed.PropLineHeight],
	}

	return own.Customs(), reads, r.refused
}

// lookup is the custom property name on the element, worked out the first time
// it is asked for; false where it is not set, or in a cycle. One that comes to a revert
// or a revert-layer gives way to the declaration left under it.
func (r reader) lookup(name string) ([]Component, bool) {
	if v, ok := r.vars[name]; ok {
		return v, v != nil
	}
	d, own := r.raw[name]
	if !own {
		custom, set := r.on.SettledCustom(name)
		if !set {
			return nil, false
		}

		return settledTokens(custom), true
	}
	if givenInGo(d) != nil {
		v, ok := r.lookupGiven(name)
		r.vars[name] = v

		return v, ok
	}
	if r.resolving[name] {
		r.cycle(name)
		return nil, false
	}
	r.resolving[name] = true
	r.stack = append(r.stack, name)
	v, ok := r.outOfCalls(name, sourceOf(d).tokens)
	registered := registryIn(r.on.Registered()).get(name)
	if ok && registered != nil && len(r.stack) > 1 {
		r.unitCycle(v)
	}
	r.stack = r.stack[:len(r.stack)-1]
	r.resolving[name] = false
	if r.cyclic[name] {
		v, ok = nil, false
		if registered != nil {
			r.refused = computed.ReadsItself
		}
	}
	if keyword := settledKeyword(v); ok && keyword.RollsBack() {
		if left := r.on.LeftUnder(name, d, keyword); left != nil {
			r.raw[name] = left
			return r.lookup(name)
		}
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

// settledTokens is a custom property an element settled on, as tokens.
func settledTokens(custom computed.Custom) []Component {
	return taintOf(parsedVar(customValueText(custom.Value)), custom.Tainted)
}

// outOfCalls is value, which the element declares name as, with its functions
// replaced: whatever custom function asked for it, it reads the element's own
// properties, never the function's, and its random()s are keyed to name alone.
func (r reader) outOfCalls(name string, value []Component) ([]Component, bool) {
	asking := *r.reading
	r.randomProp, r.calls, r.randomAt = name, 0, 0
	r.frames, r.invocation = nil, ""

	replaced, ok := r.outsideAttributes(value)

	r.randomProp, r.calls, r.randomAt = asking.randomProp, asking.calls, asking.randomAt
	r.frames, r.invocation = asking.frames, asking.invocation

	return replaced, ok
}

// customKeyword handles inherit, initial and unset on a custom property,
// and an invalid value, which is the guaranteed-invalid value.
func (r reader) customKeyword(name string, v []Component, ok bool) ([]Component, bool) {
	if !ok || globalKeyword(v) == kwInitial {
		return nil, false
	}
	if custom, has := r.on.ParentCustom(name); has {
		return settledTokens(custom), true
	}
	return nil, false
}

// ownValue is the computed value the element keeps of v, what the custom property d
// declares came to: a variable's in its kind, the text of any other.
func (r reader) ownValue(d *Declaration, v []Component) any {
	registered := registryIn(r.on.Registered()).get(d.Name())
	if registered == nil || registered.variable == nil {
		return customValue(d, v)
	}
	parent, _ := r.on.ParentCustom(d.Name())

	return registered.kept(tokensText(v), parent.Value, registered.variable.First())
}

// customValue is the computed value css keeps of v, the value of the
// custom property d declares: its text. When v is d's value as written
// (no var() to substitute, no registration), it is worked out once and
// kept on d, which every element matched by the rule reads.
func customValue(d *Declaration, v []Component) any {
	src := sourceOf(d)
	asWritten := len(v) > 0 && len(src.tokens) == len(v) && &v[0] == &src.tokens[0]
	if !asWritten {
		return tokensText(v)
	}
	if !src.hasComputed {
		src.computed, src.hasComputed = tokensText(v), true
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
