package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
)

var _ = specifiedForm(computed.PropTransitionProperty, transitionNamesText)

// transitionNamesText is v, a transition-property, as Chrome writes it: a property in
// small letters, a name no property has as written.
func transitionNamesText(v []Component) string {
	var names []string
	for _, c := range items(v) {
		if c.Kind == Comma {
			continue
		}
		name, _ := readTransitionTarget(c)
		names = append(names, name)
	}

	return namesDeclared(names)
}

// warnOfUnmoved warns of each name in d, a transition-property or a transition, that no
// property has: most often a misspelt one. A browser says nothing of it.
func (p *parser) warnOfUnmoved(d *draft) {
	if p.browser || globalKeyword(d.value) != "" {
		return
	}

	names := d.value
	switch d.name {
	case computed.PropTransitionProperty:
	case "transition":
		longhands, err := expand(d.name, items(d.value))
		if err != nil {
			return
		}
		names = longhands[computed.PropTransitionProperty]
	default:
		return
	}

	for _, name := range names {
		if name.Kind != Ident || isWord(name, kwNone) || properties.Moves(strings.ToLower(name.Text)) {
			continue
		}
		p.warnf(name.Pos, "%s: no property is named %q, nothing moves by it", d.name, name.Text)
	}
}
