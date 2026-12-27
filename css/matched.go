//ember:token-free
package css

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

// Inspector reads back what the last Compute gave an element, as CSS text: what
// devtools shows and getComputedStyle answers.
type Inspector struct {
	of cascade.StyledElement
}

// inspect is the Inspector of the element e. A program reaches one through a
// Document: ComputedStyle, ComputedValue and MatchedRules (decision 0301).
func inspect(e cascade.StyledElement) Inspector { return Inspector{of: e} }

// Origin is where the declarations of a Match come from.
type Origin uint8

const (
	// Author is a rule of one of the Document's sheets.
	Author Origin = iota
	// Agent is a rule of ember's own sheet.
	Agent
	// Inline is the element's style attribute.
	Inline
	// Hint is what the element's presentational attributes stand for, a
	// picture's width and height.
	Hint
	// DefaultStyle is what the element's control gives it by ui.DefaultStyle.
	DefaultStyle
)

// Match is one source of declarations that apply to an element: a rule
// one of whose selectors matches it, its style attribute, or its
// presentational attributes.
type Match struct {
	Origin Origin
	// Sheet is the rule's sheet, the one an @import brought it from for
	// an imported rule, nil for what is no rule.
	Sheet *Sheet
	// Selector is the rule's selectors as CSS, "" for what is no rule.
	Selector string
	// Pos is where the rule opens in its sheet.
	Pos Pos
	// Media are the @media rules the rule stands in, the outermost
	// first, and Layer its cascade layer's full name, "" in none or in
	// one without a name.
	Media []string
	Layer string
	// Containers are the @container rules it stands in, the outermost
	// first, as written.
	Containers []string
	// Scopes are the preludes of the @scope rules it stands in, the
	// outermost first, as written.
	Scopes []string
	// Declarations are what it declares, in the order written.
	Declarations []MatchedDeclaration
}

// MatchedDeclaration is one declaration of a Match.
type MatchedDeclaration struct {
	Name string
	// Value is the value as written, a var() not replaced.
	Value     string
	Important bool
	Pos       Pos
	// Overridden is set when a stronger declaration sets every property
	// this one does.
	Overridden bool
}

// Property is one property of an element after the cascade.
type Property struct {
	Name string
	// Value is the winning declaration's value for the property, a
	// shorthand's part of it, with every var() replaced and its lengths
	// in px; the parent's where it inherits, the initial value otherwise.
	// Keywords, colours, percentages and functions stay as written.
	Value string
	// Declared is set when a declaration gave the value, on the element
	// or on the ancestor it inherits it from.
	Declared bool
}

// Matched is what applies to the element as the last Compute found
// it, the strongest first: each rule of the sheets one of whose
// selectors matches it and whose @media rules hold, its style attribute
// and its presentational attributes, with the declarations a stronger
// one overrides marked. A rule's place is its strongest declaration's.
// It is empty for no element.
// Rules of pseudo-elements are left out.
func (ins Inspector) Matched() []Match {
	list := ins.of.Applying()
	winner := map[string]*Declaration{}
	for _, f := range list {
		for _, name := range properties.Longhands(f.Decl.Name()) {
			winner[name] = f.Decl
		}
	}
	type key struct {
		sheet  *Sheet
		rule   int
		origin Origin
	}
	at := map[key]int{}
	var out []Match
	for _, f := range slices.Backward(list) {
		k := key{f.Sheet, f.Rule, originOf(f)}
		if _, seen := at[k]; seen {
			continue
		}
		at[k] = len(out)
		out = append(out, matchOf(f))
	}
	for _, f := range list {
		m := &out[at[key{f.Sheet, f.Rule, originOf(f)}]]
		d := f.Decl
		m.Declarations = append(m.Declarations, MatchedDeclaration{
			Name: d.Name(), Value: declaredValue(d), Important: d.Important(), Pos: d.Pos(),
			Overridden: !winsAny(winner, d),
		})
	}
	for at := range out {
		slices.SortStableFunc(out[at].Declarations, func(a, b MatchedDeclaration) int {
			if a.Pos.Line != b.Pos.Line {
				return a.Pos.Line - b.Pos.Line
			}
			return a.Pos.Col - b.Pos.Col
		})
	}
	return out
}

// winsAny reports whether d gives one of its longhands its value, winner being the
// declaration that gives each.
func winsAny(winner map[string]*Declaration, d *Declaration) bool {
	return slices.ContainsFunc(properties.Longhands(d.Name()), func(name string) bool { return winner[name] == d })
}

func originOf(f cascade.Found) Origin {
	switch {
	case f.DefaultStyle:
		return DefaultStyle
	case f.Inline:
		return Inline
	case f.Hint:
		return Hint
	case f.Agent:
		return Agent
	}

	return Author
}

// matchOf is the Match f's declaration is of, without its declarations.
func matchOf(f cascade.Found) Match {
	if f.Sheet == nil {
		return Match{Origin: originOf(f)}
	}
	s, r := f.Sheet, &f.Sheet.Rules[f.Rule]
	m := Match{Sheet: s, Pos: r.Pos(), Origin: originOf(f)}
	if r.In != nil {
		m.Sheet = r.In
	}
	written := make([]string, len(r.Selectors()))
	for place, sel := range r.Selectors() {
		written[place] = selectorWritten(sel)
	}
	m.Selector = strings.Join(written, ", ")
	for _, media := range r.Media {
		m.Media = append(m.Media, mediaWritten(s.Media[media]))
	}
	for _, c := range r.Containers() {
		m.Containers = append(m.Containers, c.Written())
	}
	for _, sc := range rules.ScopeChain(r.Scope()) {
		m.Scopes = append(m.Scopes, sc.Written())
	}
	if r.Layer > 0 && !strings.Contains(s.Layers[r.Layer-1], anonymous) {
		m.Layer = s.Layers[r.Layer-1]
	}
	return m
}
