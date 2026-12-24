//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// Element is an element outside any page, for Resolve.
type Element struct {
	// Parent is the style it inherits from, a root's when nil.
	Parent *computed.Computed
	// Root is the root's font size, which rem reads: the initial one when 0.
	Root float32
	// Node is the element itself, for what reads its attributes.
	Node *dom.Node
	// Media is what the units of the viewport and the colour scheme read.
	Media conditions.Media
}

// Resolve is the style of an element that declares declarations, as the
// cascade applies them: the last one of a property wins, and the font's size
// counts for the lengths in em wherever it stands. The tests of the language
// use it to see what a text they read gives.
func Resolve(on Element, declarations ...*rules.Declaration) *computed.Computed {
	if on.Root == 0 {
		on.Root = initial.Font.Size
	}
	if on.Parent == nil {
		root := Element{Parent: initial, Root: on.Root, Media: on.Media}
		on.Parent = root.resolve(true, nil)
	}

	return on.resolve(false, declarations)
}

func (on Element) resolve(isRoot bool, declarations []*rules.Declaration) *computed.Computed {
	list := make([]applied, len(declarations))
	for i, d := range declarations {
		list[i].Decl = d
	}
	cascade := (&matcher{}).cascadeFor(list, "", on.Parent)

	env := &measures{
		width:  on.Media.Width,
		height: on.Media.Height,
		dark:   on.Media.Dark,
		media:  on.Media,
		props:  RegistrarPlug.Registry(nil, nil, holdsFor(on.Media)),
	}
	x := &ctx{
		c:      computed.Starting(initial, on.Parent),
		parent: on.Parent,
		em:     on.Parent.Font.Size,
		rem:    on.Root,
		root:   isRoot,
		node:   on.Node,
		env:    env,
	}
	x.cascaded(cascade, isRoot)

	return x.c
}
