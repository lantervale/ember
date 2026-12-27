package rules

import (
	"reflect"
	"slices"

	"github.com/lantervale/ember/internal/dom"
)

// Given is what an element alone is given typed: a Setting, or a Style.
type Given interface {
	// Own is it as the element keeps it.
	Own() Piece
}

// Piece is a run of what an element alone is given typed: a Style, or the declarations
// Plain.
type Piece struct {
	Style *Style
	Plain []*Declaration
}

// Own is s.
func (s *Style) Own() Piece { return Piece{Style: s} }

// typedStyle is what a node keeps of its typed style (dom.Pipeline.Styled): its own
// pieces, in the order they were written, and its default styles.
type typedStyle struct {
	pieces   []Piece
	defaults []*Style
}

// onlyDefault is a typedStyle of one default style, which a node holds without a word of
// memory of its own: most of a kit's elements are such.
type onlyDefault struct{ style *Style }

func typedOf(n *dom.Node) typedStyle {
	switch kept := dom.Data(n).Styled.(type) {
	case onlyDefault:
		return typedStyle{defaults: []*Style{kept.style}}
	case *typedStyle:
		return *kept
	}

	return typedStyle{}
}

// Pieces are what n alone is given typed, in the order they were written: those before
// the text of its style attribute, then those after it. They have the rank of the
// attribute; read them, never write them.
func Pieces(n *dom.Node) ([]Piece, []Piece) {
	kept, _ := dom.Data(n).Styled.(*typedStyle)
	if kept == nil {
		return nil, nil
	}
	at := dom.Data(n).BeforeText

	return kept.pieces[:at], kept.pieces[at:]
}

// Styled is the declarations of n's Pieces that hold for its states now.
func Styled(n *dom.Node) ([]*Declaration, []*Declaration) {
	before, after := Pieces(n)

	return holding(before, n.State()), holding(after, n.State())
}

func holding(pieces []Piece, state dom.State) []*Declaration {
	var held []*Declaration
	for _, p := range pieces {
		if p.Style != nil {
			held = append(held, p.Style.holding(state)...)
			continue
		}
		held = append(held, p.Plain...)
	}

	return held
}

// Defaults calls yield with each default style n is given, the later one winning over
// those before it. They stand over the sets of the default look, and under every sheet.
func Defaults(n *dom.Node, yield func(s *Style)) {
	switch kept := dom.Data(n).Styled.(type) {
	case onlyDefault:
		yield(kept.style)
	case *typedStyle:
		for _, s := range kept.defaults {
			yield(s)
		}
	}
}

// DefaultStyled is the declarations of n's default styles that hold for its states now.
func DefaultStyled(n *dom.Node) []*Declaration {
	var held []*Declaration
	Defaults(n, func(s *Style) { held = append(held, s.holding(n.State())...) })

	return held
}

// AddDefault gives n the default style s, over those it has.
func AddDefault(n *dom.Node, s *Style) {
	kept := typedOf(n)
	if last := len(kept.defaults) - 1; last >= 0 && kept.defaults[last] == s {
		return
	}

	defaults := slices.DeleteFunc(slices.Clone(kept.defaults), func(had *Style) bool { return had == s })
	kept.defaults = append(defaults, s)
	keep(n, kept, int(dom.Data(n).BeforeText))
}

// SetStyled gives n what is given: a setting in place of the one n had of its
// property, a Style once however often it is given; the others stay where they are.
// Written last, they win over the text of the style attribute. Settings n has already
// written after that text and after its Styles change nothing.
func SetStyled(n *dom.Node, given ...Given) {
	before, after := Pieces(n)
	if holdsAll(after, given) {
		return
	}

	before, after = clonePieces(before), clonePieces(after)
	for _, g := range given {
		piece := g.Own()
		before, after = withoutPiece(before, piece), withoutPiece(after, piece)
		after = appendPiece(after, piece)
	}

	restyle(n, before, after)
}

// Unstyle takes off n the typed declaration of the property name. A Style n has keeps
// its own.
func Unstyle(n *dom.Node, name string) {
	before, after := Pieces(n)
	if !declares(before, name) && !declares(after, name) {
		return
	}

	restyle(n, without(clonePieces(before), name), without(clonePieces(after), name))
}

func restyle(n *dom.Node, before, after []Piece) {
	kept := typedOf(n)
	kept.pieces = slices.Concat(before, after)

	keep(n, kept, len(before))
}

// keep has n keep typed, the first beforeText of its pieces written before the text of
// its style attribute.
func keep(n *dom.Node, typed typedStyle, beforeText int) {
	switch {
	case len(typed.pieces) > 0 || len(typed.defaults) > 1:
		n.SetStyled(&typed, len(typed.pieces), beforeText)
	case len(typed.defaults) == 1:
		n.SetStyled(onlyDefault{style: typed.defaults[0]}, 0, 0)
	default:
		n.SetStyled(nil, 0, 0)
	}
}

func clonePieces(pieces []Piece) []Piece {
	cloned := make([]Piece, len(pieces))
	for i, p := range pieces {
		cloned[i] = Piece{
			Style: p.Style,
			Plain: slices.Clone(p.Plain),
		}
	}

	return cloned
}

// appendPiece puts p after pieces, its declarations in the last run of them.
func appendPiece(pieces []Piece, p Piece) []Piece {
	last := len(pieces) - 1
	if p.Style != nil || last < 0 || pieces[last].Style != nil {
		return append(pieces, p)
	}
	pieces[last].Plain = append(pieces[last].Plain, p.Plain...)

	return pieces
}

// withoutPiece is pieces without what p is given in place of.
func withoutPiece(pieces []Piece, p Piece) []Piece {
	if p.Style != nil {
		return slices.DeleteFunc(pieces, func(had Piece) bool { return had.Style == p.Style })
	}
	for _, d := range p.Plain {
		pieces = without(pieces, d.WrittenName())
	}

	return pieces
}

// without is pieces without the plain declaration of the property name.
func without(pieces []Piece, name string) []Piece {
	kept := pieces[:0]
	for _, p := range pieces {
		p.Plain = slices.DeleteFunc(p.Plain, func(d *Declaration) bool { return d.WrittenName() == name })
		if p.Style != nil || len(p.Plain) > 0 {
			kept = append(kept, p)
		}
	}

	return kept
}

func declares(pieces []Piece, name string) bool {
	return slices.ContainsFunc(pieces, func(p Piece) bool {
		return slices.ContainsFunc(p.Plain, func(d *Declaration) bool { return d.WrittenName() == name })
	})
}

// holdsAll reports whether what is given stands in pieces already with no Style after
// it, which could win over it: one Style alone, or settings in the last run.
func holdsAll(pieces []Piece, given []Given) bool {
	if len(given) == 0 {
		return true
	}
	if len(pieces) == 0 {
		return false
	}

	last := pieces[len(pieces)-1]
	for _, g := range given {
		piece := g.Own()
		if piece.Style != nil {
			if len(given) > 1 || last.Style != piece.Style {
				return false
			}
			continue
		}
		if !holdsPlain(last.Plain, piece.Plain) {
			return false
		}
	}

	return true
}

func holdsPlain(list, given []*Declaration) bool {
	for _, d := range given {
		held := slices.ContainsFunc(list, func(h *Declaration) bool { return reflect.DeepEqual(h, d) })
		if !held {
			return false
		}
	}

	return true
}
