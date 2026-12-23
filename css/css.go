// Package css is the stylesheet language: what reads CSS text into a Document, and
// what gives a Document's style back as text. A program that writes its style in Go
// (ui/style) does without it.
//
// It forwards to ui and ui/css, where the language still lives, until the language
// itself moves here (decision 0299). A function that acts on an element, a Document
// or a sheet takes it first.
package css
