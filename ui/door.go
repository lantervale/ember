package ui

import (
	"io/fs"
	"slices"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/documents"
	"github.com/lantervale/ember/internal/dom"
)

// cssDoor is what ember/css reaches of ui that no program does (decision 0302).
type cssDoor struct{}

//nolint:gochecknoinits // the door is set once, as the package starts
func init() {
	documents.Set[documents.Door[*Document, *Sheet, *PreparedSheet, DocumentOption, SheetOption]](cssDoor{})
}

func (cssDoor) Inside(d *Document) documents.Document {
	return insideDocument{d}
}

func (cssDoor) Text(s *Sheet) documents.Sheet {
	return sheetSide{s}
}

func (cssDoor) CSS(text string, opts ...SheetOption) DocumentOption {
	return sheetText(text, opts...)
}

func (cssDoor) Stylesheet(fsys fs.FS, name string) DocumentOption {
	return sheetFile(fsys, name)
}

func (cssDoor) InMedia(query string) SheetOption {
	return inMedia(query)
}

func (cssDoor) FetchSheets(fetch func(url, sheet string) ([]byte, error)) DocumentOption {
	return fetchSheets(fetch)
}

func (cssDoor) InsertSheet(d *Document, before *Sheet, text string, opts ...SheetOption) *Sheet {
	return d.insertSheet(before, text, opts...)
}

func (cssDoor) PrepareSheet(text string, opts ...SheetOption) *PreparedSheet {
	return prepareSheet(text, opts...)
}

func (cssDoor) CSSPrepared(p *PreparedSheet) DocumentOption {
	return sheetPrepared(p)
}

func (cssDoor) InsertPrepared(d *Document, before *Sheet, p *PreparedSheet) *Sheet {
	return d.insertPrepared(before, p)
}

// insideDocument is a Document as ember/css sees it.
type insideDocument struct{ d *Document }

func (in insideDocument) Styled(n *dom.Node) cascade.StyledElement {
	in.d.take()

	return in.d.trans.Element(n)
}

func (in insideDocument) Restyled(n *dom.Node) cascade.StyledElement {
	in.d.restyleFor(n)

	return in.d.trans.Element(n)
}

func (in insideDocument) Resolved(n *dom.Node, property string) (string, bool) {
	return in.d.resolvedByLayout(n, property)
}

func (in insideDocument) OptionLength(n *dom.Node, property string) (computed.Length, bool) {
	return in.d.optionLength(n, property)
}

func (in insideDocument) ResolvedPseudo(n *dom.Node, pseudo, property string) (string, bool) {
	return in.d.resolvedPseudo(n, pseudo, property)
}

func (in insideDocument) Transformed(n *dom.Node) (*computed.Computed, geom.Vec2, bool) {
	return in.d.transformed(n)
}

func (in insideDocument) Register(definition any, define func(defined any) (any, error)) error {
	return in.d.register(definition, define)
}

func (in insideDocument) Registered() []any {
	return slices.Clone(in.d.registered)
}

// sheetSide is a sheet's text side as ember/css sees it.
type sheetSide struct{ s *Sheet }

func (side sheetSide) Text() string {
	return side.s.text()
}

func (side sheetSide) Replace(text string) {
	side.s.replace(text)
}

func (side sheetSide) InsertRule(i int, text string) error {
	return side.s.insertRule(i, text)
}

func (side sheetSide) Media() string {
	return side.s.mediaText()
}

func (side sheetSide) SetMedia(query string) {
	side.s.setMedia(query)
}
