package rules

import (
	"sync"

	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/counterstyles"
	"github.com/lantervale/ember/internal/fontfaces"
)

// AnonymousLayer begins the name a cascade layer without one goes by.
const AnonymousLayer = "\x00"

// Sheet is a stylesheet as the cascade reads it. What it keeps of its text
// stands in Source: nothing of it styles an element.
type Sheet struct {
	// Name is the file it came from.
	Name          string
	Rules         []SheetRule
	Keyframes     []SheetKeyframes
	CounterStyles []SheetCounterStyle
	PositionTries []PositionTry
	Faces         []SheetFontFace
	Palettes      []fontfaces.Palette
	// Hints are what attributes say of the look of elements, for a sheet of the
	// default look; a sheet read from a text has none.
	Hints []Hint
	// Media are its @media rules' queries, in the order they open.
	Media []*conditions.List
	// Layers are the full names of its cascade layers (theme.dark), in the
	// order they are first named.
	Layers []string
	// AsBrowser is whether it was read as a browser reads it.
	AsBrowser bool
	// Address is where it came from, "" when it was given none.
	Address string
	Origin  *Origin
	// Importing is set for a sheet with imports still to put in their places.
	Importing bool
	// Definitions are its custom properties and functions, as the language
	// that wrote them keeps them; nil for none.
	Definitions any
	// Source is the sheet as the language that wrote it keeps it, which only
	// that language opens; nil for none.
	Source any

	once    sync.Once
	indexed any

	named     sync.Once
	variables []*Variable
}

// SheetRule is a style rule where it stands in its sheet.
type SheetRule struct {
	Rule
	// Media are the @media rules it stands in, the outermost first, as places
	// in its sheet's list: it applies while they all hold.
	Media []int
	// Layer is the @layer it stands in, as a place from 1 in its sheet's list;
	// 0 in none.
	Layer int
	// In is the sheet an @import brought it from, nil for its sheet's own.
	In *Sheet
	// Nest is, from 1, the place among those its sheet's Source keeps of the
	// outermost rule holding others it was read from; 0 for none.
	Nest int
}

// SheetKeyframes is an @keyframes rule where it stands in its sheet.
type SheetKeyframes struct {
	Keyframes
	// Media are the @media rules it stands in, as a SheetRule's.
	Media []int
	// Written is its name as written, "" for one written in Go.
	Written string
}

// SheetCounterStyle is an @counter-style rule where it stands in its sheet.
type SheetCounterStyle struct {
	Rule *counterstyles.Rule
	// Media are the @media rules it stands in, as a SheetRule's.
	Media []int
	// Written is the rule as written.
	Written string
}

// SheetFontFace is an @font-face rule where it stands in its sheet.
type SheetFontFace struct {
	Face fontfaces.Face
	// Layer is the @layer it stands in, as a SheetRule's.
	Layer int
}

// Browser reports whether the sheet was read as a browser reads it.
func (s *Sheet) Browser() bool { return s.AsBrowser }

// From is the address the sheet came from, "" when it was given none.
func (s *Sheet) From() string { return s.Address }

// URL is the picture a url(ref) of the sheet names, as the Document's images
// are named: ref itself when it has a scheme, from the sheet's address when it
// has one (From), beside the sheet's file otherwise.
func (s *Sheet) URL(ref string) string { return s.Origin.Resolve(ref) }

// FontFaces lists the sheet's @font-face rules in order.
func (s *Sheet) FontFaces() []fontfaces.Face {
	if len(s.Faces) == 0 {
		return nil
	}

	faces := make([]fontfaces.Face, len(s.Faces))
	for i, rule := range s.Faces {
		faces[i] = rule.Face
	}

	return faces
}

// FontPaletteValues lists the sheet's @font-palette-values rules in order.
func (s *Sheet) FontPaletteValues() []fontfaces.Palette { return s.Palettes }

// Index is what build makes of the sheet for the cascade to find its rules by,
// made the first time it is asked for.
func (s *Sheet) Index(build func(s *Sheet) any) any {
	s.once.Do(func() { s.indexed = build(s) })

	return s.indexed
}

// Split is s, a sheet written in Go, as one sheet a rule, in order, then one for each of
// its keyframes. Each has all of the queries of s, so a rule's Media still say their
// places. A sheet from Go holds rules, queries and keyframes alone: what else it comes
// to hold is to be split here and joined by a Reader too.
func (s *Sheet) Split() []*Sheet {
	parts := make([]*Sheet, 0, len(s.Rules)+len(s.Keyframes))
	for _, rule := range s.Rules {
		parts = append(parts, &Sheet{
			Name:  s.Name,
			Rules: []SheetRule{rule},
			Media: s.Media,
		})
	}
	for _, frames := range s.Keyframes {
		parts = append(parts, &Sheet{
			Name:      s.Name,
			Keyframes: []SheetKeyframes{frames},
			Media:     s.Media,
		})
	}

	return parts
}
