package css

import "github.com/lantervale/ember/ui/internal/shard"

const (
	Still = iota
	Moving
)

type Computed struct {
	Align, Depth int
	Auto         bool
	shared       bool
}

type ctx struct {
	c     *Computed
	scale int
}

func (x *ctx) run() { x.next().run() }

func (x *ctx) next() *ctx {
	list := &sheet{}
	return list.first()
}

func names() []string { return shard.Split("") }
