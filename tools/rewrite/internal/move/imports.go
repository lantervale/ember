package move

import (
	"go/ast"
	"go/token"
	"slices"
	"strconv"
	"strings"
)

// addition is an import the file gets, beside the one it is most like.
type addition struct {
	path, line string
	beside     spec
}

// reimport edits the imports: those not kept go, and added come, under
// their names in the file.
func (s *text) reimport(specs, kept []spec, added []string, names map[string]string) {
	var additions []addition
	for _, path := range added {
		line := strconv.Quote(path)
		if name := names[path]; name != packageName(path) {
			line = name + " " + line
		}
		a := addition{
			path:   path,
			line:   line,
			beside: nearest(specs, path),
		}
		additions = append(additions, a)
	}
	for _, decl := range declarations(specs) {
		elsewhere := func(i spec) bool { return i.in != decl }
		had := slices.DeleteFunc(slices.Clone(specs), elsewhere)
		keeps := slices.DeleteFunc(slices.Clone(kept), elsewhere)
		gets := slices.DeleteFunc(slices.Clone(additions), func(a addition) bool { return a.beside.in != decl })
		alone := !decl.Lparen.IsValid()
		switch {
		case len(had) == len(keeps) && len(gets) == 0:
			s.repath(keeps)
		case len(keeps)+len(gets) == 0:
			s.cutLines(decl)
		case alone:
			s.redeclare(decl, keeps, gets)
		default:
			s.relist(had, keeps, gets)
			s.repath(keeps)
		}
	}
}

// nearest is the import whose path starts the most like path.
func nearest(specs []spec, path string) spec {
	return slices.MaxFunc(specs, func(a, b spec) int { return alike(a.path, path) - alike(b.path, path) })
}

// declarations are the import declarations of specs, in order.
func declarations(specs []spec) []*ast.GenDecl {
	var decls []*ast.GenDecl
	for _, i := range specs {
		if !slices.Contains(decls, i.in) {
			decls = append(decls, i.in)
		}
	}

	return decls
}

// relist edits the lines of an import block. Those that come are written
// next to their nearest, which puts them in its group; gofmt sorts it. Where
// the nearest is of the standard library, they make a group of their own
// after it.
func (s *text) relist(had, keeps []spec, gets []addition) {
	var apart []string
	for _, a := range gets {
		if a.apart() {
			apart = append(apart, a.line)
			continue
		}
		start := s.lineOf(a.beside.Pos())
		s.edits = append(s.edits, edit{start: start, end: start, text: "\t" + a.line + "\n"})
	}
	if len(apart) > 0 {
		at := s.offset(lastStandard(had).lineEnd())
		group := "\n\n\t" + strings.Join(apart, "\n\t")
		s.edits = append(s.edits, edit{start: at, end: at, text: group})
	}
	for _, i := range had {
		same := func(k spec) bool { return k.ImportSpec == i.ImportSpec }
		if !slices.ContainsFunc(keeps, same) {
			s.cutLines(i)
		}
	}
}

// repath writes the imports whose folder moves.
func (s *text) repath(keeps []spec) {
	for _, i := range keeps {
		if i.text == "" {
			continue
		}
		e := edit{
			start: s.offset(i.ImportSpec.Pos()),
			end:   s.offset(i.Path.End()),
			text:  i.text,
		}
		s.edits = append(s.edits, e)
	}
}

// redeclare writes an import without parentheses anew, as a block when it
// has come to more than one.
func (s *text) redeclare(decl *ast.GenDecl, keeps []spec, gets []addition) {
	var lines, apart []string
	for _, a := range gets {
		if a.apart() {
			apart = append(apart, a.line)
			continue
		}
		lines = append(lines, a.line)
	}
	for _, i := range keeps {
		if i.text != "" {
			lines = append(lines, i.text)
			continue
		}
		start, end := s.offset(i.ImportSpec.Pos()), s.offset(i.End())
		lines = append(lines, string(s.source[start:end]))
	}
	if len(lines) > 0 && len(apart) > 0 {
		lines = append(lines, "")
	}
	lines = append(lines, apart...)
	if len(lines) == 1 {
		s.replace(decl, "import "+lines[0])
		return
	}
	s.replace(decl, "import (\n\t"+strings.Join(lines, "\n\t")+"\n)")
}

// apart reports whether the import that comes cannot stand in the group of
// its nearest, which is the standard library's.
func (a addition) apart() bool {
	return standard(a.beside.path) && !standard(a.path)
}

// standard reports whether path is a package of the standard library: its
// first folder is no domain.
func standard(path string) bool {
	first, _, _ := strings.Cut(path, "/")

	return !strings.Contains(first, ".")
}

// lastStandard is the last import of specs that is the standard library's.
func lastStandard(specs []spec) spec {
	var last spec
	for _, i := range specs {
		if standard(i.path) {
			last = i
		}
	}

	return last
}

// Pos is where the import begins, its comment included.
func (i spec) Pos() token.Pos {
	if i.Doc != nil {
		return i.Doc.Pos()
	}

	return i.ImportSpec.Pos()
}

// lineEnd is where the import ends, the comment after it included.
func (i spec) lineEnd() token.Pos {
	if i.Comment != nil {
		return i.Comment.End()
	}

	return i.End()
}

// alike is how many folders two import paths start with in common.
func alike(a, b string) int {
	as, bs := strings.Split(a, "/"), strings.Split(b, "/")
	n := 0
	for n < len(as) && n < len(bs) && as[n] == bs[n] {
		n++
	}

	return n
}
