// Package ui stands for ember's ui: what the rules move away is still here.
package ui

type Arg any

type Node struct{ Args []Arg }

func Div(args ...Arg) *Node { return &Node{Args: args} }

func Span(args ...Arg) *Node { return &Node{Args: args} }

func Text(s string) Arg { return s }

func Style(css string) Arg { return css }
