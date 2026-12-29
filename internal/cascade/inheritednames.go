package cascade

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

// inheritedNames are the longhands that are not inherited and that some declaration sets to
// inherit, itself or through its shorthand: a child reads them off its parent as if they
// were.
type inheritedNames struct {
	longhands []string
	// whole is set when a name that is neither a longhand nor a shorthand is (all).
	whole bool
}

// learn notes a declaration of the property name, whose value names inherit or not.
func (i *inheritedNames) learn(name string, inherits bool) {
	if !inherits || properties.Known[name].Inherited {
		return
	}

	_, long := engineProps[name]
	switch {
	case strings.HasPrefix(name, "--"):
		// always inherited
	case long:
		if !slices.Contains(i.longhands, name) {
			i.longhands = append(i.longhands, name)
		}
	case properties.Shorthands[name] != nil:
		for _, long := range properties.Shorthands[name] {
			i.learn(long, true)
		}
	default:
		i.whole = true
	}
}

// rememberInherited has the parent of n keep what the declarations n alone is given set to
// inherit: no sheet says it, and n is styled again when it changes there.
func rememberInherited(n *dom.Node, declarations []*rules.Declaration) {
	parent := dom.ParentOf(n)
	if parent == nil {
		return
	}

	for _, d := range declarations {
		if !d.MayInherit() || properties.Known[d.Name()].Inherited {
			continue
		}
		kept := inheritedBelow(parent)
		if kept == nil {
			kept = &inheritedNames{}
			dom.Data(parent).SetInheritedBelow(kept)
		}
		kept.learn(d.Name(), true)
	}
}

// inheritedBelow is what the children of n read off it by declarations of their own, nil
// for nothing.
func inheritedBelow(n *dom.Node) *inheritedNames {
	kept, _ := dom.Data(n).InheritedBelow().(*inheritedNames)

	return kept
}
