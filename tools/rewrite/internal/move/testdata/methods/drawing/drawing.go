//go:build cgo

// Package drawing has a Text of its own, and errors where no C compiler is.
package drawing

import "github.com/lantervale/ember/foreign"

type label struct{}

func (label) Text() string { return "" }

func draw() (uint32, string) { return foreign.First | foreign.Second, label{}.Text() }
