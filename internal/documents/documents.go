// Package documents is the door by which ember/css reaches what no program should
// see of a Document (decision 0302). ui sets it and css opens it, each as its
// package starts.
package documents

import (
	"fmt"
	"io/fs"
	"reflect"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// Door is what css asks of ui, in ui's own types, which this package can't import:
// D is a Document, S a Sheet of one, P a sheet read ahead, DO an option of a
// Document and SO one of a sheet.
type Door[D, S, P, DO, SO any] interface {
	// Inside is what css reads of d and registers on it.
	Inside(d D) Document
	// Text is what css reads and changes of s.
	Text(s S) Sheet

	// CSS gives a Document a stylesheet written in the code.
	CSS(text string, opts ...SO) DO
	// Stylesheet gives a Document the stylesheet name of fsys.
	Stylesheet(fsys fs.FS, name string) DO
	// InMedia has a sheet apply under a media query list.
	InMedia(query string) SO
	// FetchSheets has a Document fetch the sheets its imports name.
	FetchSheets(fetch func(url, sheet string) ([]byte, error)) DO
	// InsertSheet adds a stylesheet to d before one it has, after them all for nil.
	InsertSheet(d D, before S, text string, opts ...SO) S

	// PrepareSheet reads a stylesheet ahead of its Document.
	PrepareSheet(text string, opts ...SO) P
	// CSSPrepared is CSS for a sheet read ahead.
	CSSPrepared(p P) DO
	// InsertPrepared is InsertSheet for a sheet read ahead.
	InsertPrepared(d D, before S, p P) S
}

// Document is the inside of a Document.
type Document interface {
	// Styled is n as the last frame styled it, its Document's sheets as they stand.
	Styled(n *dom.Node) cascade.StyledElement
	// Restyled is n styled again first where it, or an element above it, changed.
	Restyled(n *dom.Node) cascade.StyledElement
	// Resolved is a property of n as layout resolves it, false where its computed
	// value stands.
	Resolved(n *dom.Node, property string) (string, bool)
	// OptionLength is what the position option that n's anchors placed it by gives an
	// inset, a size or a margin in place of its declarations, false where those stand.
	OptionLength(n *dom.Node, property string) (computed.Length, bool)
	// ResolvedPseudo is a property of n's pseudo-element pseudo, before or after, as
	// layout resolves it: its width and height as used, false where its computed
	// value stands.
	ResolvedPseudo(n *dom.Node, pseudo, property string) (string, bool)
	// Transformed is the style n shows with and the size its transform is resolved
	// against, false for an element with no box.
	Transformed(n *dom.Node) (*computed.Computed, geom.Vec2, bool)
	// Register changes the custom properties scripts registered by define, as
	// cascade.Transitions.Redefine does, and keeps definition among them.
	Register(definition any, define func(defined any) (any, error)) error
	// Registered are the definitions Register kept, in order.
	Registered() []any
}

// Sheet is the text side of a stylesheet of a Document.
type Sheet interface {
	Text() string
	Replace(text string)
	InsertRule(i int, text string) error
	Media() string
	SetMedia(query string)
}

//nolint:gochecknoglobals // the one door of a process, set at init
var door any

// Set makes d the door. ui calls it once, at its init.
func Set[T any](d T) {
	door = d
}

// Open is the door as a T, a Door in the types ui sets it with. Another T is a
// mistake of ember's, not of a program, and panics.
func Open[T any]() T {
	opened, fits := door.(T)
	if !fits {
		panic(fmt.Sprintf("documents: the door is a %T, asked for as a %s", door, reflect.TypeFor[T]()))
	}

	return opened
}
