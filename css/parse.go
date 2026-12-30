package css

import (
	"cmp"
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/fontfaces"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
)

// Warning is something a sheet says that ui drops.
type Warning = rules.Warning //nolint:errname // the name programs know it by

// Component is a component value: a token, or a function or a block with
// what it holds. A block has the Kind of its opening token (LParen,
// LBracket or LBrace).
type Component struct {
	Token
	Args []Component
	// Tainted marks a value attr() produced, or one read from it
	// (taint.go).
	Tainted bool
	// end is where what stands after it starts, in the text its tokens are of.
	end uint32
}

func (c Component) String() string {
	switch c.Kind {
	case Function:
		return c.Text + "(" + join(c.Args) + ")"
	case LParen:
		return "(" + join(c.Args) + ")"
	case LBracket:
		return "[" + join(c.Args) + "]"
	case LBrace:
		return "{" + join(c.Args) + "}"
	case EOF, Ident, AtKeyword, Hash, String, BadString, URL, BadURL, Delim, Number, Percentage, Dimension, Whitespace,
		CDO, CDC, Colon, Semicolon, Comma, RBracket, RParen, RBrace:
		// nothing special for these tokens
	}
	return c.Token.String()
}

// asWritten writes cs as they were written: each run of whitespace whole,
// where join writes one space, and each identifier escaped as needed.
func asWritten(cs []Component) string {
	var b strings.Builder
	for _, c := range cs {
		switch c.Kind {
		case Function:
			b.WriteString(c.Text + "(" + asWritten(c.Args) + ")")
		case LParen:
			b.WriteString("(" + asWritten(c.Args) + ")")
		case LBracket:
			b.WriteString("[" + asWritten(c.Args) + "]")
		case LBrace:
			b.WriteString("{" + asWritten(c.Args) + "}")
		case Whitespace:
			b.WriteString(cmp.Or(c.Text, " "))
		case Ident:
			b.WriteString(selectors.Identifier(c.Text))
		case EOF, AtKeyword, Hash, String, BadString, URL, BadURL, Delim, Number, Percentage, Dimension,
			CDO, CDC, Colon, Semicolon, Comma, RBracket, RParen, RBrace:
			b.WriteString(c.String())
		}
	}
	return b.String()
}

func join(cs []Component) string {
	var b strings.Builder
	for _, c := range cs {
		b.WriteString(c.String())
	}
	return b.String()
}

// ParseOption says how a sheet or a style attribute is read.
type ParseOption func(*parser)

// Browser reads a sheet, or a style attribute, written for browsers: its
// @supports rules apply where ui supports what they ask, its @layer
// rules are cascade layers, and each vendor's prefixed names are read as
// that vendor's table has them (vendors.go): a plain name where Chrome
// reads one, nothing where Chrome drops them. Without it each of these
// is a warning.
func Browser() ParseOption { return func(p *parser) { p.browser = true } }

// From gives a sheet the address it was fetched from: a url() in it is
// then resolved from that address, as a browser does, where a sheet
// without one names files beside its own.
func From(address string) ParseOption { return func(p *parser) { p.from = address } }

// Scripted reads a style attribute's declarations as a script's typed OM
// sets them, past the check a text gets: a corner radius below zero,
// written calc(-3.14%) as the attribute holds it, is kept as its computed
// value, -3.14%, and drawn as 0, as Chrome keeps it; every other property
// holds a value below its range to 0, as it holds a calculation. The
// declarations stand beside the attribute's text through ui.SetStyled,
// which is how light hands ember what attributeStyleMap.set is given.
func Scripted() ParseOption { return func(p *parser) { p.scripted = true } }

// Load reads and parses the stylesheet name in fsys. The error is only for
// reading; what the sheet gets wrong comes back as warnings.
func Load(fsys fs.FS, name string, opts ...ParseOption) (*Sheet, []Warning, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, nil, fmt.Errorf("css: %w", err)
	}
	text, _ := Decode(data, "")
	s, warns := Parse(name, text, opts...)
	return s, warns, nil
}

// Parse reads a stylesheet. name only labels warnings. What it can't use
// is dropped with a warning, as browsers drop it, and the rest is kept.
func Parse(name, src string, opts ...ParseOption) (*Sheet, []Warning) {
	src = preprocess(src) // the names of the sheet are parts of the text it keeps
	p := parser{file: name, src: src, toks: Tokenize(src)}
	for _, o := range opts {
		o(&p)
	}
	p.sheet = &Sheet{Name: name, AsBrowser: p.browser, Source: &sheetText{}}
	if p.browser {
		sourceText(p.sheet).src = src
	}
	if name != "" {
		p.origin = rules.InDirectory(path.Dir(name))
	}
	if p.from != "" {
		if at, err := url.Parse(p.from); err == nil {
			p.origin, p.sheet.Address = rules.AtAddress(at), p.from
		} else {
			p.warnf(Pos{Line: 1, Col: 1}, "the sheet's address %q is no address: %v", p.from, err)
		}
	}
	p.sheet.Origin = p.origin
	p.rules(scope{})
	return p.sheet, p.warns
}

// ParseInline reads a style attribute's declarations.
func ParseInline(src string, opts ...ParseOption) ([]Declaration, []Warning) {
	src = preprocess(src)
	p := parser{src: src, toks: Tokenize(src)}
	for _, o := range opts {
		o(&p)
	}
	return p.inline()
}

// languageStyleReader reads a style attribute from its tokens.
type languageStyleReader struct{}

//nolint:gochecknoinits // the language plugs itself in
func init() { cascade.StyleReaderPlug = languageStyleReader{} }

func (languageStyleReader) Declared(text string, browser bool) ([]Declaration, []Warning) {
	text = preprocess(text)
	p := parser{src: text, toks: Tokenize(text), browser: browser}

	return p.inline()
}

// Attribute reads value as the value alone of the property name. One with a semicolon or an
// !important in it is no value, as in Chrome: it declares neither its property nor another.
func (languageStyleReader) Attribute(name, value string) []Declaration {
	value = preprocess(value)
	p := parser{src: value, toks: Tokenize(value), browser: true}
	declaration := []Component{
		{Token: Token{Kind: Ident, Text: name}},
		{Token: Token{Kind: Colon, Text: ":"}},
	}
	for p.peek().Kind != EOF {
		c := p.component()
		if c.Kind == Semicolon || c.Kind == Delim && c.Text == "!" {
			return nil
		}
		declaration = append(declaration, c)
	}

	return p.declarations(declaration)
}

func (p *parser) inline() ([]Declaration, []Warning) {
	var block []Component
	for p.peek().Kind != EOF {
		block = append(block, p.component())
	}
	return p.declarations(block), p.warns
}

type parser struct {
	file string
	// src is the text toks are of, as Tokenize split it; "" where no declaration is to
	// keep its place in it.
	src   string
	toks  []Token
	i     int
	warns []Warning
	// browser reads what is written for browsers (Browser), scripted what a
	// script's typed OM set (Scripted), and from is the sheet's address (From).
	browser  bool
	scripted bool
	from     string
	sheet    *Sheet
	origin   *rules.Origin
	// sources holds what the language keeps of the declarations read, by
	// the chunk.
	sources sources
	// depth counts the @media, @supports and @layer blocks being read,
	// and begun is whether a rule an @import must come before was read.
	depth int
	begun bool
	// names are the namespaces declared so far, and named is whether an @namespace was read, which
	// an @import must come before too.
	names *namespaces
	named bool
	// holding counts the rules holding others being read, one inside the
	// other: style rules, and @scope rules out of any.
	holding int
	// texts are the CSSOM texts of the rules holding rules being read,
	// the outermost first: what is read in one is a part of it.
	texts []*nestText
}

// part gives the rule holding rules being read a part: a run of
// declarations or a rule read in it.
func (p *parser) part(text string) {
	if len(p.texts) == 0 {
		return
	}
	top := p.texts[len(p.texts)-1]
	top.parts = append(top.parts, textPart{text: text})
}

// partOfDeclarations gives the rule holding rules being read the run decls
// as a part, written only when its text is asked for.
func (p *parser) partOfDeclarations(decls []Declaration) {
	if len(p.texts) == 0 || len(decls) == 0 {
		return
	}
	top := p.texts[len(p.texts)-1]
	top.parts = append(top.parts, textPart{decls: decls})
}

// atHead is the head of the at-rule t that is about to be read, as
// written: its name and its prelude up to its block.
func (p *parser) atHead(t Token) string {
	var b strings.Builder
	for _, tok := range p.toks[p.i:] {
		if tok.Kind == LBrace || tok.Kind == Semicolon || tok.Kind == EOF {
			break
		}
		b.WriteString(tok.String())
	}
	return strings.TrimSpace("@" + t.Text + " " + strings.TrimSpace(b.String()))
}

// nestedHead is a style rule's selectors as CSSOM writes them: the
// outermost rule's as read, a nested rule's in their relative form, an
// & before each that had none.
func nestedHead(prelude []Component, n *nesting, sels []Selector, names *namespaces) string {
	if n != nil {
		if relative, err := names.parseSelectors(n.relative(prelude, delimiter("&"))); err == nil {
			sels = relative
		}
	}
	written := make([]string, len(sels))
	for i, sel := range sels {
		written[i] = selectorWritten(sel)
	}
	return strings.Join(written, ", ")
}

// scope is the @media, @container and @scope rules and the @layer a
// rule stands in, and the style rule it is nested in.
type scope struct {
	media      []int
	containers []*conditions.ContainerRule
	layer      int
	starting   bool
	scoped     *rules.Scope
	nest       *nesting
}

// rules reads rules up to the end of the sheet, or of the block they
// stand in.
func (p *parser) rules(in scope) {
	if in.nest != nil {
		p.nestedRules(in, nil)
		return
	}
	for p.item(in) {
	}
}

// item reads the next rule, or the white space before it, and reports
// whether there may be more: false at the end of the sheet, or of the
// block the rules stand in.
func (p *parser) item(in scope) bool {
	t := p.peek()
	switch t.Kind {
	case EOF:
		return false
	case Whitespace, CDO, CDC:
		p.next()
	case AtKeyword:
		p.next()
		p.atRule(t, in)
	case RBrace:
		if p.depth > 0 {
			p.next()
			return false
		}
		p.styleRule(in)
	case Ident, Function, Hash, String, BadString, URL, BadURL, Delim, Number, Percentage, Dimension, Colon, Semicolon,
		Comma, LBracket, RBracket, LParen, RParen, LBrace:
		p.styleRule(in)
	}
	return true
}

// styleRule reads a style rule and the rules nested in it. The
// outermost one, when it nests any, keeps its text for String.
func (p *parser) styleRule(in scope) {
	start, pos := p.i, p.peek().Pos
	prelude, ok := p.selectorPrelude()
	if !ok {
		return
	}
	sels, written, ok := p.selectors(prelude, in.nest)
	if !ok {
		p.skipBlock()
		return
	}
	p.begun = true
	from, outer := len(p.sheet.Rules), p.holding == 0
	inner := in
	inner.nest = &nesting{sels: sels, written: p.names.spelled(written), defaulted: p.names.ofDefault() != nil}
	text := &nestText{head: nestedHead(prelude, in.nest, sels, p.names)}
	p.texts = append(p.texts, text)
	p.depth++
	p.holding++
	nested := p.nestedRules(inner, &rules.RuleParts{Selectors: sels, Pos: pos})
	p.holding--
	p.depth--
	p.texts = p.texts[:len(p.texts)-1]
	p.partOfRule(text, nested)
	if outer && nested {
		p.written(start, from, in, text.String())
	}
}

// partOfRule gives the rule holding the style rule text is of its text as a
// part, in one line when it holds no rule; nothing is written for a rule held
// by none, the usual one.
func (p *parser) partOfRule(text *nestText, nested bool) {
	if len(p.texts) == 0 {
		return
	}
	if nested {
		p.part(text.String())
		return
	}

	p.part(text.line())
}

// written keeps the text of the tokens from start on as the nest of the
// rules from from on, read in in, and cssom as CSSOM writes the nest.
func (p *parser) written(start, from int, in scope, cssom string) {
	if from == len(p.sheet.Rules) {
		return
	}
	var text strings.Builder
	for _, t := range p.toks[start:p.i] {
		text.WriteString(t.String())
	}
	first := p.sheet.Rules[from]
	n := nest{text: strings.TrimSpace(text.String()), media: len(first.Media) - len(in.media),
		containers: len(first.Containers()) - len(in.containers), starting: first.Starting() && !in.starting,
		scopes: len(rules.ScopeChain(first.Scope())) - len(rules.ScopeChain(in.scoped)), cssom: cssom}
	kept := sourceText(p.sheet)
	kept.nests = append(kept.nests, n)
	for i := from; i < len(p.sheet.Rules); i++ {
		p.sheet.Rules[i].Nest = len(kept.nests)
	}
}

// selectorPrelude reads a style rule's selectors up to its block, which
// it enters.
func (p *parser) selectorPrelude() ([]Component, bool) {
	pos := p.peek().Pos
	var prelude []Component
	for {
		switch k := p.peek().Kind; {
		case k == EOF || k == RBrace && p.depth > 0:
			p.warnf(pos, "rule has no { block }")
			return nil, false
		case k == LBrace:
			p.next()
			return prelude, true
		}
		prelude = append(prelude, p.component())
	}
}

// selectors reads a style rule's selector list, a nested rule's relative
// to the rule it stands in; written is the list as read, which an & of
// the rules nested in it stands for. A rule a browser refuses whole, at
// the top of the sheet, marks it refused.
func (p *parser) selectors(prelude []Component, n *nesting) ([]Selector, []Component, bool) {
	prelude = n.resolve(prelude)
	top := n == nil && p.holding == 0 && p.depth == 0
	if p.browser {
		var kept treatment
		prelude, kept = vendorSelectors(prelude)
		if kept == dropped && top {
			sourceText(p.sheet).refused = true
		}
		if kept != warned {
			return nil, nil, false
		}
	}
	sels, err := p.names.parseSelectors(prelude)
	if err != nil {
		p.warnf(err.Pos, "%s; rule dropped", err.Msg)
		kept := sourceText(p.sheet)
		kept.refused = kept.refused || top
		return nil, nil, false
	}
	return sels, trim(prelude), true
}

// refuse marks the rule being read as one a browser refuses whole, at the top of the
// sheet, where a script would not find it.
func (p *parser) refuse() {
	if p.holding == 0 && p.depth == 0 {
		sourceText(p.sheet).refused = true
	}
}

// nestedRules reads the block of a style rule, or of a group rule in
// one, up to its end. lead, the style rule, takes the declarations
// before anything nested; a run of them after a nested rule is a rule of
// its own in its place, of the selectors of the rule it stands in, as
// Chrome's CSSNestedDeclarations. It reports whether anything was
// nested.
func (p *parser) nestedRules(in scope, lead *rules.RuleParts) bool {
	var decls []Declaration
	nested := false
	flush := func() {
		switch {
		case lead != nil:
			lead.Declarations = p.taken(lead.Selectors, decls)
			p.add(*lead, in)
			p.partOfDeclarations(lead.Declarations)
			lead = nil
		case len(decls) > 0:
			r := rules.RuleParts{
				Selectors:    in.nest.sels,
				Declarations: p.taken(in.nest.sels, decls),
				Pos:          decls[0].Pos(),
			}
			p.add(r, in)
			p.partOfDeclarations(r.Declarations)
		}
		decls = nil
	}
	for {
		switch t := p.peek(); t.Kind {
		case EOF:
			flush()
			return nested
		case RBrace:
			p.next()
			flush()
			return nested
		case Whitespace, Semicolon, CDO, CDC:
			p.next()
		case AtKeyword:
			p.next()
			name, ok := p.atName(t)
			if !ok || !p.nestable(name) {
				if ok {
					p.warnf(t.Pos, "@%s is not supported inside a style rule", t.Text)
				}
				p.skipAtRule()
				continue
			}
			flush()
			nested = true
			text := &nestText{head: p.atHead(t), group: true}
			p.texts = append(p.texts, text)
			p.atRule(t, in)
			p.texts = p.texts[:len(p.texts)-1]
			p.part(text.String())
		case Ident, Function, Hash, String, BadString, URL, BadURL, Delim, Number, Percentage, Dimension, Colon, Comma,
			LBracket, RBracket, LParen, RParen, LBrace:
			if d, ok := p.nestedDeclaration(); ok {
				decls = append(decls, d...)
				continue
			}
			flush()
			nested = true
			p.styleRule(in)
		}
	}
}

// add puts the rule of parts in the sheet, in what in stands for.
func (p *parser) add(parts rules.RuleParts, in scope) {
	parts.Containers = in.containers
	parts.Starting = in.starting
	parts.Scope = in.scoped

	p.sheet.Rules = append(p.sheet.Rules, rules.SheetRule{
		Rule:  rules.NewRule(parts),
		Media: in.media,
		Layer: in.layer,
	})
}

// nestedDeclaration reads a declaration where a nested rule may stand
// instead. What holds a { block } is a rule, which it leaves unread and
// reports false for, unless it reads as a declaration whose value is
// that block alone, or a custom property's.
func (p *parser) nestedDeclaration() ([]Declaration, bool) {
	start := p.i
	var part []Component
	block := false
	for k := p.peek().Kind; k != EOF && k != Semicolon && k != RBrace; k = p.peek().Kind {
		c := p.component()
		block = block || c.Kind == LBrace
		part = append(part, c)
	}
	if block {
		rest := trim(part[1:])
		value := []Component(nil)
		if part[0].Kind == Ident && len(rest) > 0 && rest[0].Kind == Colon {
			value = trim(rest[1:])
		}
		custom := part[0].Kind == Ident && strings.HasPrefix(part[0].Text, "--")
		if value == nil || !custom && (len(value) != 1 || value[0].Kind != LBrace) {
			p.i = start
			return nil, false
		}
	}
	if p.peek().Kind == Semicolon {
		p.next()
	}
	return p.declarations(part), true
}

// taken are the declarations of decls a rule of sels takes: a rule of
// pseudo-elements alone says which of its declarations none of them
// takes; in a rule shared with elements those are left out of the
// pseudo-element's cascade without a word, as in Chrome.
func (p *parser) taken(sels []Selector, decls []Declaration) []Declaration {
	kept, refused := properties.TakenBy(sels, decls)
	for _, d := range refused {
		p.warnf(d.Pos(), "%s", properties.NotTaken(sels, &d))
	}

	return kept
}

// atName is the name of an at-rule as ui reads it, a vendor's as the
// plain one it stands for; false for one a browser's sheet drops.
func (p *parser) atName(t Token) (string, bool) {
	name := strings.ToLower(t.Text)
	if v, rest := vendorOf(name); v != nil && p.browser {
		as, other := v.atRule(rest)
		if as == "" && other == dropped {
			return "", false
		}
		if as != "" {
			name = as
		}
	}
	return name, true
}

// nestable reports whether the at-rule name may stand in a style rule:
// the conditional and grouping rules, which hold declarations and rules.
func (p *parser) nestable(name string) bool {
	switch name {
	case atMedia, kwContainer, "starting-style", kwScope:
		return true
	case atSupports, atLayer:
		return p.browser
	}
	return false
}

func (p *parser) atRule(t Token, in scope) {
	name, read := p.atName(t)
	if !read {
		p.skipAtRule()
		return
	}
	began := p.begun
	if name != "import" && name != "charset" && name != atNamespace && p.blockFollows() {
		p.begun = true
	}
	switch {
	case name == "import":
		p.importRule(t)
	case name == atNamespace:
		p.namespace(t)
	case name == "font-face":
		if f, ok := p.fontFace(t.Pos); ok {
			rule := rules.SheetFontFace{Face: f, Layer: in.layer}
			p.sheet.Faces = append(p.sheet.Faces, rule)
		}
	case name == "font-palette-values":
		p.fontPaletteValues(t)
	case name == atMedia:
		p.media(t, in)
	case name == kwContainer:
		p.container(t, in)
	case name == atKeyframes:
		p.keyframes(t, in)
	case name == "starting-style":
		p.startingStyle(t, in)
	case name == kwScope:
		p.scope(t, in)
	case name == "counter-style":
		p.counterStyle(t, in)
	case name == computed.PropPositionTry:
		p.positionTry(t)
	case name == "property":
		p.propertyRule(t, in)
	case name == "function":
		p.functionRule(t, in)
	case name == atSupports && p.browser:
		p.supports(t, in)
	case name == atLayer && p.browser:
		p.layer(t, in)
	case name == "charset":
		p.skipAtRule()
	default:
		p.warnf(t.Pos, "@%s is not supported", t.Text)
		p.begun = began
		p.skipAtRule()
	}
}

// prelude reads an at-rule up to its block, which it enters, or to its
// end without one.
func (p *parser) prelude() ([]Component, bool) {
	var cs []Component
	for {
		switch k := p.peek().Kind; {
		case k == EOF || k == RBrace && p.depth > 0:
			return cs, false
		case k == Semicolon:
			p.next()
			return cs, false
		case k == LBrace:
			p.next()
			return cs, true
		}
		cs = append(cs, p.component())
	}
}

// block reads the rules of the block just entered.
func (p *parser) block(in scope) {
	p.depth++
	p.rules(in)
	p.depth--
}

// skipBlock leaves the block just entered, unread.
func (p *parser) skipBlock() {
	for k := p.peek().Kind; k != EOF; k = p.peek().Kind {
		if k == RBrace {
			p.next()
			return
		}
		p.component()
	}
}

func (p *parser) media(t Token, in scope) {
	prelude, block := p.prelude()
	if !block {
		p.warnf(t.Pos, "@media has no { block }")
		return
	}
	queries := mediaParser{browser: p.browser, warn: p.warnf}
	p.sheet.Media = append(p.sheet.Media, queries.list(prelude))
	in.media = append(slices.Clip(in.media), len(p.sheet.Media)-1)
	p.block(in)
}

// container reads an @container rule, dropped whole when its prelude is
// malformed, as Chrome drops it.
func (p *parser) container(t Token, in scope) {
	prelude, block := p.prelude()
	if !block {
		p.warnf(t.Pos, "@container has no { block }")
		return
	}
	queries := mediaParser{container: true, warn: p.warnf}
	r, ok := queries.containerRule(prelude)
	if !ok {
		p.warnf(t.Pos, "@container: %q is no container condition; the rule is dropped",
			strings.TrimSpace(join(prelude)))
		p.skipBlock()
		return
	}
	in.containers = append(slices.Clip(in.containers), r)
	p.block(in)
}

// startingStyle reads an @starting-style rule: its rules style where a
// transition starts from on an element that had no style.
func (p *parser) startingStyle(t Token, in scope) {
	if _, block := p.prelude(); !block {
		p.warnf(t.Pos, "@starting-style has no { block }")
		return
	}
	in.starting = true
	p.block(in)
}

// keyframes reads an @keyframes rule: its name, then keyframes of a
// selector list and a block of declarations each.
func (p *parser) keyframes(t Token, in scope) {
	prelude, block := p.prelude()
	if !block {
		p.warnf(t.Pos, "@keyframes has no { block }")
		return
	}
	name := items(prelude)
	if len(name) != 1 || keyframesName(name[0]) != nil {
		p.warnf(t.Pos, "@keyframes: %q is no keyframes name", strings.TrimSpace(join(prelude)))
		p.skipBlock()
		return
	}
	var frames []rules.Keyframe
	keep := func() {
		p.sheet.Keyframes = append(p.sheet.Keyframes, rules.SheetKeyframes{
			Keyframes: rules.NewKeyframes(name[0].Text, frames),
			Media:     in.media,
			Written:   name[0].String(),
		})
	}

	var sel []Component
	for kind := p.peek().Kind; kind != EOF; kind = p.peek().Kind {
		switch kind {
		case RBrace:
			p.next()
			keep()
			return
		case LBrace:
			frames = append(frames, p.keyframe(sel, p.component().Args)...)
			sel = nil
			continue
		case EOF, Ident, Function, AtKeyword, Hash, String, BadString, URL, BadURL, Delim, Number, Percentage, Dimension,
			Whitespace, CDO, CDC, Colon, Semicolon, Comma, LBracket, RBracket, LParen, RParen:
			// part of the next keyframe's selectors
		}
		sel = append(sel, p.component())
	}
	keep()
}

// keyframe reads one keyframe: a keyframe for each offset sel gives,
// none when one of them is no offset. Its declarations leave out what
// a keyframe can't set: !important, which Chrome ignores there, and the
// properties that don't animate.
func (p *parser) keyframe(sel, block []Component) []rules.Keyframe {
	var at []float32
	for _, part := range splitOn(sel, func(c Component) bool { return c.Kind == Comma }) {
		cs := items(part)
		switch {
		case len(cs) == 1 && isWord(cs[0], "from"):
			at = append(at, 0)
		case len(cs) == 1 && isWord(cs[0], "to"):
			at = append(at, 1)
		case len(cs) == 1 && cs[0].Kind == Percentage && cs[0].Num >= 0 && cs[0].Num <= 100:
			at = append(at, float32(cs[0].Num/100))
		default:
			pos := Pos{}
			if len(sel) > 0 {
				pos = sel[0].Pos
			}
			p.warnf(pos, "@keyframes: %q is no keyframe selector; keyframe dropped", strings.TrimSpace(join(part)))
			return nil
		}
	}
	var decls []Declaration
	for _, d := range p.declarations(block) {
		if why := cascade.NoKeyframeSets(&d); why != "" {
			p.warnf(d.Pos(), "%s", why)

			continue
		}
		decls = append(decls, d)
	}
	out := make([]rules.Keyframe, len(at))
	for i, a := range at {
		out[i] = rules.NewKeyframe(a, decls)
	}
	return out
}

// supports reads an @supports rule's block where ui supports what it
// asks, and leaves it out otherwise, as a browser does.
func (p *parser) supports(t Token, in scope) {
	prelude, block := p.prelude()
	switch {
	case !block:
		p.warnf(t.Pos, "@supports has no { block }")
	case p.names.supported(prelude):
		p.block(in)
	default:
		p.skipBlock()
	}
}

// supported answers an @supports condition: a (property: value) holds
// when a sheet read as a browser's keeps that declaration, a
// selector(…) when it keeps that selector, and any other function
// doesn't.
func (ns *namespaces) supported(cond []Component) bool {
	cs := items(cond)
	if len(cs) == 0 {
		return false
	}
	if isWord(cs[0], "not") {
		return len(cs) == 2 && !ns.supportedIn(cs[1])
	}
	result, joined := ns.supportedIn(cs[0]), ""
	for i := 1; i < len(cs); i += 2 {
		if i+1 >= len(cs) || !isWord(cs[i], "and", "or") || joined != "" && !isWord(cs[i], joined) {
			return false
		}
		joined = strings.ToLower(cs[i].Text)
		if next := ns.supportedIn(cs[i+1]); joined == kwAnd {
			result = result && next
		} else {
			result = result || next
		}
	}
	return result
}

func (ns *namespaces) supportedIn(c Component) bool {
	asked := parser{browser: true}
	switch {
	case c.Kind == Function && strings.EqualFold(c.Text, "selector"):
		isList := slices.ContainsFunc(c.Args, func(a Component) bool { return a.Kind == Comma })
		if isList {
			return false
		}

		var outside *nesting
		sels, kept := vendorSelectors(outside.resolve(slices.Clone(c.Args)))
		if kept != warned {
			return false
		}
		_, err := ns.strictly().parseSelectors(sels)
		return err == nil
	case c.Kind == Function && strings.EqualFold(c.Text, "font-tech"):
		tech := items(trim(c.Args))
		return len(tech) == 1 && tech[0].Kind == Ident && fontfaces.ColourTech(tech[0].Text)
	case c.Kind != LParen:
		return false
	}
	inner := trim(c.Args)
	if tail := items(inner); len(tail) > 1 && tail[0].Kind == Ident && tail[1].Kind == Colon {
		_, ok := asked.declaration(slices.Clone(inner))
		return ok
	}
	return ns.supported(inner)
}

// layer reads @layer a, b; which only orders layers, and @layer a { … },
// whose rules stand in a, a layer of its own when it has no name.
func (p *parser) layer(t Token, in scope) {
	prelude, block := p.prelude()
	var names []string
	for _, part := range splitOn(prelude, func(c Component) bool { return c.Kind == Comma }) {
		name, ok := layerName(trim(part))
		if !ok && (!block || len(trim(prelude)) > 0) {
			p.warnf(t.Pos, "@layer: %q is no layer name", strings.TrimSpace(join(part)))
			if block {
				p.skipBlock()
			}
			return
		}
		names = append(names, name)
	}
	switch {
	case !block && in.nest != nil:
		p.warnf(t.Pos, "@layer without a block is dropped inside a style rule, as in Chrome")
	case !block:
		for _, name := range names {
			p.declare(in.layer, name)
		}
	case len(names) > 1:
		p.warnf(t.Pos, "@layer: a block takes one name")
		p.skipBlock()
	default:
		p.begun = true
		if names[0] == "" {
			names[0] = fmt.Sprint(anonymous, len(p.sheet.Layers))
		}
		in.layer = p.declare(in.layer, names[0])
		p.block(in)
	}
}

// layerName reads a.b.c.
func layerName(cs []Component) (string, bool) {
	var name strings.Builder
	for i, c := range cs {
		switch {
		case i%2 == 0 && c.Kind == Ident:
			name.WriteString(c.Text)
		case i%2 == 1 && c.Kind == Delim && c.Text == "." && i+1 < len(cs):
			name.WriteByte('.')
		default:
			return "", false
		}
	}
	return name.String(), name.Len() > 0
}

// declare names the layer name inside the layer parent (0 for none),
// and the layers it stands in, each at its place from 1 in the sheet's
// list.
func (p *parser) declare(parent int, name string) int {
	full := ""
	if parent > 0 {
		full = p.sheet.Layers[parent-1] + "."
	}
	at := 0
	for _, part := range strings.Split(name, ".") {
		full += part
		at = slices.Index(p.sheet.Layers, full) + 1
		if at == 0 {
			p.sheet.Layers = append(p.sheet.Layers, full)
			at = len(p.sheet.Layers)
		}
		full += "."
	}
	return at
}

func (p *parser) warnf(pos Pos, format string, args ...any) {
	p.warns = append(p.warns, Warning{File: p.file, Pos: pos, Msg: fmt.Sprintf(format, args...)})
}

func (p *parser) peek() Token { return p.toks[p.i] }

// blockFollows reports whether the at-rule being read has a block after
// its prelude rather than a ; or the end: an at-rule but a statement
// (@import, @charset, @layer) is no rule without one, so an @import may
// still follow it, as Chrome reads @media; and @page;.
func (p *parser) blockFollows() bool {
	depth := 0
	for _, t := range p.toks[p.i:] {
		switch t.Kind {
		case Function, LParen, LBracket:
			depth++
		case RParen, RBracket:
			depth = max(depth-1, 0)
		case LBrace:
			if depth == 0 {
				return true
			}
		case Semicolon, RBrace:
			if depth == 0 {
				return false
			}
		case EOF:
			return false
		case Ident, AtKeyword, Hash, String, BadString, URL, BadURL, Delim, Number, Percentage, Dimension,
			Whitespace, CDO, CDC, Colon, Comma:
		}
	}
	return false
}

func (p *parser) next() Token {
	t := p.toks[p.i]
	if t.Kind != EOF {
		p.i++
	}
	return t
}

func (p *parser) skipAtRule() {
	for {
		switch p.peek().Kind {
		case EOF:
			return
		case Semicolon:
			p.next()
			return
		case LBrace:
			p.component()
			return
		case RBrace:
			if p.depth > 0 {
				return
			}
		case Ident, Function, AtKeyword, Hash, String, BadString, URL, BadURL, Delim, Number, Percentage, Dimension,
			Whitespace, CDO, CDC, Colon, Comma, LBracket, RBracket, LParen, RParen:
			// nothing special for these tokens
		}
		p.component()
	}
}

func (p *parser) component() Component {
	c := p.componentOpen()
	c.end = p.peek().at

	return c
}

// componentOpen is component without its end.
func (p *parser) componentOpen() Component {
	t := p.next()
	var closer Kind
	switch t.Kind {
	case Function, LParen:
		closer = RParen
	case LBracket:
		closer = RBracket
	case LBrace:
		closer = RBrace
	case EOF, Ident, AtKeyword, Hash, String, BadString, URL, BadURL, Delim, Number, Percentage, Dimension, Whitespace,
		CDO, CDC, Colon, Semicolon, Comma, RBracket, RParen, RBrace:
		return Component{Token: t}
	}
	c := Component{Token: t}
	for {
		switch p.peek().Kind {
		case closer:
			p.next()
			return c
		case EOF:
			return c
		case Ident, Function, AtKeyword, Hash, String, BadString, URL, BadURL, Delim, Number, Percentage, Dimension,
			Whitespace, CDO, CDC, Colon, Semicolon, Comma, LBracket, RBracket, LParen, RParen, LBrace, RBrace:
			// nothing special for these tokens
		}
		c.Args = append(c.Args, p.component())
	}
}

func (p *parser) declarations(block []Component) []Declaration {
	var out []Declaration
	for i := 0; i < len(block); {
		c := block[i]
		switch c.Kind {
		case Whitespace, Semicolon:
			i++
			continue
		case EOF, Ident, Function, AtKeyword, Hash, String, BadString, URL, BadURL, Delim, Number, Percentage, Dimension,
			CDO, CDC, Colon, Comma, LBracket, RBracket, LParen, RParen, LBrace, RBrace:
			// nothing special for these tokens
		}
		end := i
		for end < len(block) && block[end].Kind != Semicolon {
			end++
			if c.Kind == AtKeyword && block[end-1].Kind == LBrace {
				// a nested at-rule ends with its block
				break
			}
		}
		part := block[i:end]
		i = end
		switch c.Kind {
		case Ident:
			if d, ok := p.declaration(part); ok {
				out = append(out, d)
			}
		case AtKeyword:
			p.warnf(c.Pos, "@%s is not supported", c.Text)
		case EOF, Function, Hash, String, BadString, URL, BadURL, Delim, Number, Percentage, Dimension, Whitespace, CDO, CDC,
			Colon, Semicolon, Comma, LBracket, RBracket, LParen, RParen, LBrace, RBrace:
			p.warnf(c.Pos, "expected a property name, found %q", c.String())
		}
	}
	return out
}

func (p *parser) declaration(part []Component) (Declaration, bool) {
	name := part[0]
	rest := trim(part[1:])
	if len(rest) == 0 || rest[0].Kind != Colon {
		p.warnf(name.Pos, "expected ':' after %q", name.Text)
		return Declaration{}, false
	}
	d := draft{pos: name.Pos, scripted: p.scripted}
	d.value, d.important = withoutImportant(trim(rest[1:]))
	d.name = name.Text
	custom := strings.HasPrefix(d.name, "--")
	if !custom {
		d.name = strings.ToLower(d.name)
	}
	if len(d.value) == 0 && !custom {
		p.warnf(name.Pos, "%s has no value", d.name)
		return Declaration{}, false
	}
	written, foreign := d.name, false
	d.text = p.textOf(d.value)
	if !p.vendorProperty(&d) {
		return Declaration{}, false
	}
	if d.name != written {
		d.text = "" // a vendor's property, whose words may have been read as plain ones
	}
	d.standPhysically()
	if d.name == "page-break-inside" {
		// the old name, its auto and avoid break-inside's too
		d.name = computed.PropBreakInside
	}
	if p.browser && !custom {
		foreign = vendorValues(d.value)
	}
	if msg := checkProperty(d.name); msg != "" {
		if d.name != written {
			msg = written + ": " + msg
		}
		p.warnf(name.Pos, "%s", msg)
		return Declaration{}, false
	}
	if err := checkUnsettled(d.name, d.value); err != nil {
		p.warnf(name.Pos, "%s: %v", d.name, err)
		return Declaration{}, false
	}
	if !custom && !p.keyRandoms(&d) {
		return Declaration{}, false
	}
	if !custom && !p.checkSiblings(&d, foreign) {
		return Declaration{}, false
	}
	late := custom || hasVar(d.value)
	if !late {
		if err := validate(d.name, d.value); err != nil {
			if !foreign {
				p.warnf(d.value[0].Pos, "%s: %v", d.name, err)
			}
			return Declaration{}, false
		}
		p.warnOfUnmoved(&d)
	}
	return d.declaration(p.origin, late, p.sources.next()), true
}

// textOf is value as it stands in the text p reads, "" where the text does not say it:
// one that holds a vendor's word, which is read as a plain one.
func (p *parser) textOf(value []Component) string {
	if p.src == "" || len(value) == 0 || vendorWord(value) {
		return ""
	}

	return p.src[value[0].at:value[len(value)-1].end]
}

func vendorWord(value []Component) bool {
	return slices.ContainsFunc(value, func(c Component) bool {
		word := c.Kind == Ident || c.Kind == Function

		return word && strings.HasPrefix(c.Text, "-") || vendorWord(c.Args)
	})
}

// checkSiblings holds d, whose value waits for the element's place among its siblings
// and for nothing the page says, to its property's grammar with a place of 1; false,
// with a warning unless the value is foreign, where the property does not take it.
func (p *parser) checkSiblings(d *draft, foreign bool) bool {
	if !hasSiblingPlace(d.value) || !onlyPlaced(d.value) || hasRandom(d.value) {
		return true
	}

	err := validate(d.name, firstSibling(d.value))
	if err != nil && !foreign {
		p.warnf(d.value[0].Pos, "%s: %v", d.name, err)
	}

	return err == nil
}

// keyRandoms checks the random()s of d, a declaration of a property,
// and gives each the key Chrome writes for it, keyed to the property's
// unprefixed name, logical or physical as written; false, with a
// warning, where one is not a random() the property takes.
func (p *parser) keyRandoms(d *draft) bool {
	if !hasRandom(d.value) || !onlyRandom(d.value) {
		return true // one that substitutes is keyed then (substituteKeyed)
	}
	if err := checkRandoms(d.value); err != nil {
		p.warnf(d.value[0].Pos, "%s: %v", d.name, err)
		return false
	}
	d.value = keyRandoms(d.value, d.writtenName())
	if !randomFits(d.name, d.value) {
		p.warnf(d.value[0].Pos, "%s takes no random() of this type", d.name)
		return false
	}
	return true
}

// vendorProperty reads d, a declaration of a vendor's property in a
// browser's sheet, as the plain one the vendor reads it as, and reports
// false when the vendor drops it.
func (p *parser) vendorProperty(d *draft) bool {
	if as, ok := oldNames[d.name]; ok && p.browser {
		d.name = as
		return true
	}
	v, plain := vendorOf(d.name)
	if v == nil || !p.browser {
		return true
	}
	written := d.name
	as, other := v.property(plain)
	if as == "" {
		return other != dropped
	}
	d.name = as
	v.plainWords(plain, d.value)
	if v != &webkit {
		return true
	}
	var err error
	if d.value, err = webkitMask(plain, d.value); err != nil {
		p.warnf(d.pos, "%s: %v", written, err)
		return false
	}
	return true
}

func trim(cs []Component) []Component {
	for len(cs) > 0 && cs[0].Kind == Whitespace {
		cs = cs[1:]
	}
	for len(cs) > 0 && cs[len(cs)-1].Kind == Whitespace {
		cs = cs[:len(cs)-1]
	}
	return cs
}
