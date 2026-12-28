// Package css is the stylesheet language: what reads CSS text into a Document, and
// what gives a Document's style back as text. A program that writes its style in Go
// (ui/style) does without it.
//
// It is the language's one home since the cut (decision 0299). A function that acts
// on an element, a Document or a sheet takes it first.
//
//ember:token-free
package css
