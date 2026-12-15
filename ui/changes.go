package ui

import "github.com/lantervale/ember/ui/internal/dom"

// changes are what a frame changed since the last one drew: the elements
// css restyled, and whether a layout ran. The paint draws again the
// chunks that hold them (decision 0286).
type changes struct {
	nodes []*dom.Node
	laid  bool
}

func (c *changes) restyled(n *dom.Node) { c.nodes = append(c.nodes, n) }

func (c *changes) reset() {
	clear(c.nodes)
	c.nodes, c.laid = c.nodes[:0], false
}
