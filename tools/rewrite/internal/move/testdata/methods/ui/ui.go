// Package ui has methods that take text.
package ui

import "github.com/lantervale/ember/ui/internal/dom"

type Node = dom.Node

type Sheet struct{ text string }

func (s *Sheet) Text() string { return s.text }

type Document struct{ root Node }

func (d *Document) Root() *Node { return &d.root }

func (d *Document) AddSheet(text string, more ...string) *Sheet { return &Sheet{text: text} }

func (d *Document) Sheets() int { return 0 }

func Div() *Node { return &Node{} }

func inside(n *Node) { n.SetStyle("") }
