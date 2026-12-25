package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/values"
)

// containerFeatures are the size features a container answers, by name.
//
//nolint:gochecknoglobals,goconst // the container features' table
var containerFeatures = map[string]*conditions.Feature{
	"width":        conditions.Width,
	"height":       conditions.Height,
	"inline-size":  conditions.Width,
	"block-size":   conditions.Height,
	"aspect-ratio": conditions.AspectRatio,
	"orientation":  conditions.Orientation,
}

// containerRule reads an @container rule's prelude: a list of
// conditions, each a name, a query or a name then a query. A malformed
// one drops the rule.
func (p *mediaParser) containerRule(prelude []Component) (*conditions.ContainerRule, bool) {
	var queries []conditions.ContainerQuery
	for _, part := range splitOn(prelude, func(c Component) bool { return c.Kind == Comma }) {
		q, ok := p.containerQuery(items(part))
		if !ok {
			return nil, false
		}
		queries = append(queries, q)
	}
	written := strings.TrimSpace(join(prelude))

	return conditions.NewContainerRule(written, queries...), true
}

func (p *mediaParser) containerQuery(toks []Component) (conditions.ContainerQuery, bool) {
	var none conditions.ContainerQuery
	name := ""
	if len(toks) > 0 && toks[0].Kind == Ident && !isWord(toks[0], "not") {
		if isWord(toks[0], kwNone, "and", "or", "default") {
			return none, false
		}
		name, toks = toks[0].Text, toks[1:]
	}
	if len(toks) == 0 {
		return conditions.NewContainerQuery(name, nil), name != ""
	}

	p.standardStyle = false
	cond, ok := p.condition(toks, true)
	if !ok {
		return none, false
	}
	if p.standardStyle {
		never := conditions.AnyOf()
		cond = &never
	}

	return conditions.NewContainerQuery(name, cond), true
}

// containerLengthOf reads a container query's length: a zero, or a
// length in any unit, calc() of them included.
func containerLengthOf(v []Component) (conditions.Value, bool) {
	if len(v) != 1 {
		return conditions.Value{}, false
	}
	if v[0].Kind == Number && v[0].Num == 0 {
		return conditions.Value{}, true
	}
	d, err := parseDim(v[0])
	if err != nil || d.Type() != typeLength || d.HasPercent() {
		return conditions.Value{}, false
	}
	if d.Em == 0 && d.Rem == 0 && d.RelMask() == 0 && !d.HasTerms() {
		return conditions.Number(d.Px), true
	}
	return conditions.MeasuredLength(d), true
}

// styleQuery reads style(): one custom property, or conditions on
// several in parentheses.
func (p *mediaParser) styleQuery(fn Component) conditions.Condition {
	inner := items(fn.Args)
	if len(inner) > 0 && (inner[0].Kind == LParen || isWord(inner[0], "not")) {
		p.inStyle = true
		cond, ok := p.condition(inner, true)
		p.inStyle = false
		if !ok {
			p.warn(fn.Pos, "@container: %s is no style query; its query never holds", fn.String())
			return conditions.Unknown()
		}
		return *cond
	}
	return p.styleFeature(fn, fn.Args)
}

// styleFeature reads --name or --name: value.
func (p *mediaParser) styleFeature(at Component, args []Component) conditions.Condition {
	toks := trim(args)
	if q, ok := parseRangeQuery(toks); ok {
		return conditions.Compared(q)
	}
	if len(toks) == 0 || toks[0].Kind != Ident || !strings.HasPrefix(toks[0].Text, "--") {
		p.standardStyle = true
		p.warn(at.Pos, "@container: style() reads custom properties alone, not %s; the condition never holds",
			strings.TrimSpace(join(args)))
		return conditions.Unknown()
	}
	name := toks[0].Text
	rest := trim(toks[1:])
	if len(rest) == 0 {
		return conditions.Has(name)
	}
	if rest[0].Kind != Colon {
		p.warn(at.Pos, "@container: %s is no style query; its query never holds", at.String())
		return conditions.Unknown()
	}
	value := join(trim(rest[1:]))

	return conditions.Compared(&valueQuery{name: name, value: value})
}

// valueQuery is style(--name: value): the custom property has that text, whether it is
// kept as text or, a variable of Go, in its kind.
type valueQuery struct {
	name, value string
}

// Holds answers q on a container of the custom properties vars.
func (q *valueQuery) Holds(vars computed.Customs, _ *values.Units) bool {
	kept, set := vars.Get(q.name)

	return set && customValueText(kept.Value) == q.value
}
