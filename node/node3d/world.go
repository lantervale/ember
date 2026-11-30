package node3d

import (
	"github.com/lantervale/ember/node"
	"github.com/lantervale/ember/render"
	"github.com/lantervale/ember/world"
)

func init() { //nolint:gochecknoinits // registers the package's node types on import
	node.Register(node.Type{New: func() node.Noded { return NewEnvironment() }})
}

// Environment is a scene's environment: while it is in the World, its look
// lights the scene, the sun's direction coming from the scene's Sun.
type Environment struct {
	node.Empty
	Environment *render.Environment `node:"prop"`
}

func NewEnvironment() *Environment {
	return &Environment{Empty: *node.NewEmpty(), Environment: render.NewEnvironment()}
}

func (w *Environment) GetEnvironment() *render.Environment { return w.Environment }

type looks struct{ world.Group[render.Lit] }

// environment is the World's first environment, nil when it has none.
func environment(w *world.World) *render.Environment {
	l, ok := world.TryResource[looks](w)
	if !ok {
		l = world.SetResource(w, &looks{})
		w.AddView(l)
	}
	for e := range l.All() {
		return e.GetEnvironment()
	}
	return nil
}
