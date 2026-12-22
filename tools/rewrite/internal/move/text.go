package move

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/token"
	"slices"
)

// text is Go source being edited: a file, or a piece of one in a page.
// Only the bytes that change are touched, so it keeps the layout its
// author gave it.
type text struct {
	tokens *token.File
	source []byte
	edits  []edit
	// before is how much was put before the source to have it parsed.
	before int
}

// offset is where pos is in the source.
func (s *text) offset(pos token.Pos) int { return max(0, s.tokens.Offset(pos)-s.before) }

// edit replaces the bytes from start to end.
type edit struct {
	start, end int
	text       string
}

func (s *text) replace(n ast.Node, text string) {
	e := edit{
		start: s.offset(n.Pos()),
		end:   s.offset(n.End()),
		text:  text,
	}
	s.edits = append(s.edits, e)
}

// lineOf is the offset of the start of pos's line.
func (s *text) lineOf(pos token.Pos) int {
	return s.offset(s.tokens.LineStart(s.tokens.Line(pos)))
}

// cutLines removes the lines n is on.
func (s *text) cutLines(n ast.Node) {
	last := s.tokens.Line(n.End())
	end := len(s.source)
	if last < s.tokens.LineCount() {
		end = s.offset(s.tokens.LineStart(last + 1))
	}
	s.edits = append(s.edits, edit{start: s.lineOf(n.Pos()), end: end})
}

// made is the text with its edits, as they were given.
func (s *text) made() []byte {
	slices.SortStableFunc(s.edits, func(a, b edit) int {
		if a.start != b.start {
			return a.start - b.start
		}

		return min(a.end-a.start, 1) - min(b.end-b.start, 1) // what is put before a text comes before it
	})
	var out bytes.Buffer
	at := 0
	for _, e := range s.edits {
		out.Write(s.source[at:e.start])
		out.WriteString(e.text)
		at = e.end
	}
	out.Write(s.source[at:])

	return out.Bytes()
}

// apply is the text with its edits, laid out. A text gofmt had nothing to
// say about still has nothing said about it: names of another length move
// the comments they are lined up with.
func (s *text) apply() ([]byte, error) {
	if len(s.edits) == 0 {
		return s.source, nil
	}
	made := s.made()
	formatted, err := format.Source(s.source)
	if err != nil || !bytes.Equal(formatted, s.source) {
		return made, nil //nolint:nilerr // code gofmt cannot read, or laid out its own way, stays so
	}

	return format.Source(made)
}
