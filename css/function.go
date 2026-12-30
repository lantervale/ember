package css

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/conditions"
)

// customFunction is an @function rule: its parameters, the type its
// result computes to (any value when universal), and its declarations,
// result's and its local custom properties', each under the @media
// rules it stands in.
type customFunction struct {
	name    string
	params  []funcParam
	returns syntax
	decls   []funcDecl
	written string
}

type funcParam struct {
	name   string
	syntax syntax
	def    []Component
	hasDef bool
}

type funcDecl struct {
	name  string
	value []Component
	media []*conditions.List
}

// maxCallDepth bounds custom functions calling custom functions.
const maxCallDepth = 32

// functionRule reads an @function rule into the sheet; one whose
// prelude or a parameter's type doesn't read is dropped, as in Chrome.
func (p *parser) functionRule(t Token, in scope) {
	prelude, block := p.prelude()
	if !block {
		p.warnf(t.Pos, "@function has no { block }")
		p.refuse()
		return
	}
	var body []Component
	for k := p.peek().Kind; k != EOF && k != RBrace; k = p.peek().Kind {
		body = append(body, p.component())
	}
	p.next()
	f, err := functionPrelude(prelude)
	if err != nil {
		p.warnf(t.Pos, "@function %s: %v; the rule is dropped", strings.TrimSpace(join(prelude)), err)
		p.refuse()
		return
	}
	f.written = "@function " + strings.TrimSpace(join(prelude)) + " {" + join(body) + "}"
	p.functionBody(&f, body, nil)
	define(p.sheet, func(d *definitions) {
		d.functions = append(d.functions, definition[*customFunction]{
			name:  f.name,
			rule:  &f,
			media: in.media,
			layer: in.layer,
		})
	})
}

// functionPrelude reads --name(parameters) returns <type>.
func functionPrelude(prelude []Component) (customFunction, error) {
	cs := trim(prelude)
	if len(cs) == 0 || cs[0].Kind != Function || !strings.HasPrefix(cs[0].Text, "--") {
		return customFunction{}, errors.New("a function is named --name(")
	}
	f := customFunction{name: cs[0].Text, returns: syntax{universal: true}}
	if args := trim(cs[0].Args); len(args) > 0 {
		for _, part := range splitOn(args, isComma) {
			prm, err := functionParam(trim(part))
			if err != nil {
				return customFunction{}, err
			}
			f.params = append(f.params, prm)
		}
	}
	rest := trim(cs[1:])
	if len(rest) > 0 {
		if !isWord(rest[0], "returns") {
			return customFunction{}, errors.New("only returns and a type follow the parameters")
		}
		syn, err := typeOf(trim(rest[1:]))
		if err != nil {
			return customFunction{}, err
		}
		f.returns = syn
	}
	return f, nil
}

// functionParam reads --name <type>? (: default)?.
func functionParam(cs []Component) (funcParam, error) {
	if len(cs) == 0 || !dashed(cs[0]) {
		return funcParam{}, errors.New("a parameter is named --name")
	}
	prm := funcParam{name: cs[0].Text, syntax: syntax{universal: true}}
	rest := trim(cs[1:])
	colon := len(rest)
	for i, c := range rest {
		if c.Kind == Colon {
			colon = i
			break
		}
	}
	typ := trim(rest[:colon])
	if len(typ) > 0 {
		syn, err := typeOf(typ)
		if err != nil {
			return funcParam{}, err
		}
		prm.syntax = syn
	}
	if colon < len(rest) {
		prm.def, prm.hasDef = trim(rest[colon+1:]), true
		if len(typ) > 0 && wideKeyword(prm.def) != "" {
			return funcParam{}, fmt.Errorf("the default of %s, which has a type, is %s", prm.name, join(prm.def))
		}
		if err := checkDefault(prm.syntax, prm.def); err != nil {
			return funcParam{}, fmt.Errorf("the default of %s: %w", prm.name, err)
		}
	}
	return prm, nil
}

// typeOf reads a function's type: one part of a syntax, as <length> or <length>#, or
// a whole syntax in type().
func typeOf(cs []Component) (syntax, error) {
	if len(cs) == 1 && cs[0].Kind == Function && strings.EqualFold(cs[0].Text, "type") {
		return parseSyntax(syntaxText(cs[0].Args))
	}

	syn, err := parseSyntax(syntaxText(cs))
	if err != nil {
		return syntax{}, err
	}
	if len(syn.parts) != 1 {
		return syntax{}, fmt.Errorf("the type %s stands in type()", syn)
	}

	return syn, nil
}

// functionBody reads the declarations of a function's body, those of
// its @media rules under them, and of its @supports rules that hold.
func (p *parser) functionBody(f *customFunction, body []Component, media []*conditions.List) {
	for i := 0; i < len(body); {
		c := body[i]
		if c.Kind == Whitespace || c.Kind == Semicolon {
			i++
			continue
		}
		if c.Kind == AtKeyword {
			end := i + 1
			for end < len(body) && body[end].Kind != LBrace && body[end].Kind != Semicolon {
				end++
			}
			prelude := body[i+1 : min(end, len(body))]
			if end < len(body) && body[end].Kind == LBrace {
				switch strings.ToLower(c.Text) {
				case atMedia:
					q := mediaParser{warn: p.warnf}
					p.functionBody(f, body[end].Args, append(media[:len(media):len(media)], q.list(prelude)))
				case atSupports:
					if p.names.supported(prelude) {
						p.functionBody(f, body[end].Args, media)
					}
				default:
					p.warnf(c.Pos, "@%s is not supported in @function", c.Text)
				}
			}
			i = end + 1
			continue
		}
		end := i
		for end < len(body) && body[end].Kind != Semicolon {
			end++
		}
		part := trim(body[i:end])
		i = end
		rest := trim(part[1:])
		name := part[0].Text
		if part[0].Kind != Ident || len(rest) == 0 || rest[0].Kind != Colon ||
			name != "result" && !strings.HasPrefix(name, "--") {
			p.warnf(part[0].Pos, "@function %s takes result and custom properties, found %q", f.name, join(part))
			continue
		}
		value := trim(rest[1:])
		if err := checkBodyValue(value); err != nil {
			p.warnf(part[0].Pos, "@function %s: %s: %v", f.name, name, err)
			continue
		}
		f.decls = append(f.decls, funcDecl{name: name, value: value, media: media})
	}
}

// frame is a custom function's call: its parameters' values, nil for
// the guaranteed-invalid value, the parameters still to be given their
// defaults, and its local custom properties as declared. resolving are the
// defaults and the locals being worked out, the innermost last, and cyclic
// those of them found in a cycle. read are the locals asked for, and again is
// set once the call is asked for again while it is worked out.
type frame struct {
	fn        *customFunction
	vals      map[string][]Component
	defaults  map[string]funcParam
	locals    map[string][]Component
	resolving []string
	cyclic    map[string]bool
	read      map[string]bool
	again     bool
}

func newFrame(fn *customFunction) *frame {
	return &frame{
		fn:       fn,
		vals:     map[string][]Component{},
		defaults: map[string]funcParam{},
		locals:   map[string][]Component{},
		cyclic:   map[string]bool{},
		read:     map[string]bool{},
	}
}

// has reports whether name is a local or a parameter of the call.
func (fr *frame) has(name string) bool {
	_, local := fr.locals[name]
	_, given := fr.vals[name]
	_, byDefault := fr.defaults[name]

	return local || given || byDefault
}

// enter begins working name out, false where it is being worked out already:
// it and all that asked for it since are in a cycle then.
func (fr *frame) enter(name string) bool {
	at := slices.Index(fr.resolving, name)
	if at < 0 {
		fr.resolving = append(fr.resolving, name)
		return true
	}
	for _, asking := range fr.resolving[at:] {
		fr.cyclic[asking] = true
	}

	return false
}

// leave ends what enter began, and reports whether name was found in a cycle.
func (fr *frame) leave(name string) bool {
	fr.resolving = fr.resolving[:len(fr.resolving)-1]
	inCycle := fr.cyclic[name]
	delete(fr.cyclic, name)

	return inCycle
}

// functionEntry is a custom function whose defaults are being worked out: cyclic
// once one of them calls it, straight or through another function.
type functionEntry struct {
	fn     *customFunction
	cyclic bool
}

// call is what the custom function call c stands for: its result for
// the arguments given, in the element's context; false when no function
// of its name is defined, it calls itself, or its result is invalid.
func (r reader) call(c Component) ([]Component, bool) {
	f := registryIn(r.on.Registered()).function(c.Text)
	if f == nil || max(len(r.frames), len(r.entering)) >= maxCallDepth {
		return nil, false
	}
	if r.enteredAgain(f) {
		return nil, false
	}
	if r.calledAgain(f) {
		return nil, false
	}
	var args [][]Component
	if a := trim(c.Args); len(a) > 0 {
		args = splitOn(a, func(c Component) bool { return c.Kind == Comma })
	}
	if len(args) > len(f.params) {
		return nil, false
	}
	// each call is an element of its own to an element-scoped random()
	r.calls++
	outer := r.invocation
	r.invocation = outer + "/" + r.randomProp + "#" + strconv.Itoa(r.calls)
	defer func() { r.invocation = outer }()
	fr := newFrame(f)
	if !r.readArguments(fr, args) {
		return nil, false
	}
	var result []Component
	hasResult := false
	for i := range f.decls {
		d := &f.decls[i]
		if !r.holds(d.media) {
			continue
		}
		if d.name == "result" {
			result, hasResult = d.value, true
		} else {
			fr.locals[d.name] = d.value
		}
	}
	if !hasResult {
		return nil, false
	}
	r.frames = append(r.frames, fr)
	v, ok := r.outsideAttributes(result)
	r.callUnread(fr)
	r.frames = r.frames[:len(r.frames)-1]
	if !ok || fr.again {
		return nil, false
	}
	if !f.returns.universal {
		r.readFont(v)
		// a typed result works out its random()s, keyed to the function
		v = r.elementMath(v, f.name+" result")
		text, typed := r.typed(f.returns, v)
		if !typed {
			return nil, false
		}
		return parsedVar(text), true
	}
	return v, true
}

// calledAgain reports whether f is one of the functions being called, and marks
// it and those it called since as in a cycle then.
func (r reader) calledAgain(f *customFunction) bool {
	at := slices.IndexFunc(r.frames, func(fr *frame) bool { return fr.fn == f })
	if at < 0 {
		return false
	}
	for _, fr := range r.frames[at:] {
		fr.again = true
	}

	return true
}

// callUnread works out the locals of fr, the innermost call, that its result did
// not read and that call a function: a cycle through one of them is a cycle too.
// It leaves the random()s of the declaration the keys they had.
func (r reader) callUnread(fr *frame) {
	calls, randomAt, earlyAt := r.calls, r.randomAt, r.earlyAt
	for name, declared := range fr.locals {
		if !fr.read[name] && callsFunction(declared) {
			r.localValue(len(r.frames)-1, name, declared)
		}
	}
	r.calls, r.randomAt, r.earlyAt = calls, randomAt, earlyAt
}

// callsFunction reports whether v calls a custom function.
func callsFunction(v []Component) bool {
	return slices.ContainsFunc(v, func(c Component) bool {
		return isCall(c) || callsFunction(c.Args)
	})
}

// enteredAgain reports whether f is called while its own defaults are
// worked out, and marks it cyclic then.
func (r reader) enteredAgain(f *customFunction) bool {
	for _, e := range r.entering {
		if e.fn == f {
			e.cyclic = true
			return true
		}
	}

	return false
}

// readArguments gives fr the value of each parameter of its function, for
// args or by default; false when a parameter without a default is given none,
// or when a default calls the function, which makes the whole call invalid. An
// argument given is the caller's, so a call of the same function in it is no
// cycle; one that is invalid, or not of the parameter's type, leaves the
// parameter its default.
func (r reader) readArguments(fr *frame, args [][]Component) bool {
	for i, prm := range fr.fn.params {
		var value []Component
		if i < len(args) {
			value = r.argument(fr.fn.name, prm, trim(args[i]))
		}
		if value == nil && prm.hasDef {
			fr.defaults[prm.name] = prm
			continue
		}
		if i >= len(args) {
			return false
		}
		fr.vals[prm.name] = value
	}

	return r.readDefaults(fr)
}

// readDefaults works out the defaults fr's parameters are left, each in the
// call itself, where it reads the parameters before it but no local; false when
// one of them calls the function.
func (r reader) readDefaults(fr *frame) bool {
	entered := &functionEntry{fn: fr.fn}
	r.entering = append(r.entering, entered)
	r.frames = append(r.frames, fr)

	for _, prm := range fr.fn.params {
		if _, left := fr.defaults[prm.name]; left {
			r.defaultValue(len(r.frames)-1, prm)
		}
	}

	r.frames = r.frames[:len(r.frames)-1]
	r.entering = r.entering[:len(r.entering)-1]

	return !entered.cyclic
}

// defaultValue works out the default of prm, a parameter of the call at depth
// at, and keeps it as the parameter's value.
func (r reader) defaultValue(at int, prm funcParam) []Component {
	fr := r.frames[at]
	if !fr.enter(prm.name) {
		return nil
	}

	frames := r.frames
	r.frames = frames[:at+1]
	value, ok := r.outsideAttributes(prm.def)
	keyword := wideKeyword(value)
	if keyword == kwInherit {
		value, ok = r.fromCaller(at, prm.name)
	}
	if ok && (keyword == "" || keyword == kwInherit) {
		value = r.ofType(fr.fn.name, prm, value)
	} else {
		value = nil
	}
	r.frames = frames

	if fr.leave(prm.name) {
		value = nil
	}
	delete(fr.defaults, prm.name)
	fr.vals[prm.name] = value

	return value
}

// fromCaller is the custom property name where the call at depth at was made:
// in the function that calls it, else on the element.
func (r reader) fromCaller(at int, name string) ([]Component, bool) {
	frames := r.frames
	r.frames = frames[:at]
	value, ok := r.named(name)
	r.frames = frames

	return value, ok
}

// holds reports whether every query list of media holds.
func (r reader) holds(media []*conditions.List) bool {
	for _, m := range media {
		if !r.on.MediumMatches(m) {
			return false
		}
	}
	return true
}

// argument is the value of the parameter prm of the function fn for arg, the
// argument given, computed as its type says; nil for the guaranteed-invalid
// value.
func (r reader) argument(fn string, prm funcParam, arg []Component) []Component {
	if len(arg) == 1 && arg[0].Kind == LBrace {
		arg = trim(arg[0].Args)
	}
	value, ok := r.substitute(arg)
	if !ok {
		return nil
	}

	return r.ofType(fn, prm, value)
}

// ofType is value computed as the type of the parameter prm of the function fn,
// nil where it is not of that type.
func (r reader) ofType(fn string, prm funcParam, value []Component) []Component {
	if prm.syntax.universal {
		return value
	}
	r.readFont(value)
	// a typed parameter works out its random()s, keyed to the function
	value = r.elementMath(value, fn+" "+prm.name)
	text, typed := r.typed(prm.syntax, value)
	if !typed {
		return nil
	}

	return parsedVar(text)
}

// frameVar is the value of the custom property name in the custom
// functions being called, the innermost first: a local, else a
// parameter. found is false when none of them has it.
func (r reader) frameVar(name string) ([]Component, bool, bool) {
	at := r.frameOf(name)
	if at < 0 {
		return nil, false, false
	}

	fr := r.frames[at]
	if declared, local := fr.locals[name]; local {
		value, ok := r.localValue(at, name, declared)
		return value, ok, true
	}
	value := r.parameter(at, name)

	return value, value != nil, true
}

// frameOf is the depth of the innermost call that has name, -1 when none has.
func (r reader) frameOf(name string) int {
	for at := len(r.frames) - 1; at >= 0; at-- {
		if r.frames[at].has(name) {
			return at
		}
	}

	return -1
}

// parameter is the value of name in the call at depth at, for its argument or
// by default; nil for the guaranteed-invalid value, and where the function has
// no such parameter. The defaults are worked out in turn, so one still left is
// asked for by its own default, a cycle, or by an earlier parameter's, for which
// it has no value yet.
func (r reader) parameter(at int, name string) []Component {
	fr := r.frames[at]
	if prm, left := fr.defaults[name]; left && slices.Contains(fr.resolving, name) {
		return r.defaultValue(at, prm)
	}

	return fr.vals[name]
}

// localValue is what the local name of the call at depth at comes to, declared
// as declared: a keyword every property takes says which other value it has.
func (r reader) localValue(at int, name string, declared []Component) ([]Component, bool) {
	fr := r.frames[at]
	fr.read[name] = true
	if !fr.enter(name) {
		return nil, false
	}

	frames := r.frames
	r.frames = frames[:at+1]
	value, ok := r.outsideAttributes(declared)
	if keyword := wideKeyword(value); ok && keyword != "" {
		value, ok = r.localKeyword(at, name, keyword)
	}
	if ok {
		value, ok = r.typedLocal(fr.fn, name, value)
	}
	r.frames = frames

	if fr.leave(name) {
		return nil, false
	}

	return value, ok
}

// localKeyword is the value keyword gives the local name of the call at depth
// at: a parameter's own for initial, the caller's for inherit. The others leave
// it invalid, as Chrome 158 does: a function has nothing to roll back to.
func (r reader) localKeyword(at int, name, keyword string) ([]Component, bool) {
	switch keyword {
	case kwInitial:
		value := r.parameter(at, name)
		return value, value != nil
	case kwInherit:
		return r.fromCaller(at, name)
	default:
		return nil, false
	}
}

// wideKeyword is the keyword v is alone, one every property takes, in lower
// case; "" for any other value.
func wideKeyword(v []Component) string {
	v = trim(v)
	isKeyword := len(v) == 1 &&
		isWord(v[0], kwInitial, kwInherit, kwUnset, kwRevert, kwRevertLayer, kwRevertRule)
	if !isKeyword {
		return ""
	}

	return strings.ToLower(v[0].Text)
}

// typedLocal is v, the value of the local name of the function fn,
// computed as the type of fn's parameter of that name, if it has a typed
// one, its random()s keyed to the function.
func (r reader) typedLocal(fn *customFunction, name string, v []Component) ([]Component, bool) {
	for _, prm := range fn.params {
		if prm.name != name || prm.syntax.universal {
			continue
		}
		v = r.elementMath(v, fn.name+" "+name)
		text, typed := r.typed(prm.syntax, v)
		if !typed {
			return nil, false
		}
		return parsedVar(text), true
	}
	return v, true
}

// function is the custom function name, nil when none is defined.
func (g *registry) function(name string) *customFunction {
	if g == nil {
		return nil
	}
	return g.functions[name]
}
