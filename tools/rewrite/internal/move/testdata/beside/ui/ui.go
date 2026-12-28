// Package ui names the nodes of another package.
package ui

import "github.com/lantervale/ember/ui/internal/dom"

type Node = dom.Node

type Document struct{}

func (d *Document) BorderBox(n *Node) int { return 0 }
