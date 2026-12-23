package move

import (
	"go/ast"
	"go/types"
	"strconv"
	"strings"
)

// resolve finds the methods rules move: ui may only give its name to a
// type another package has.
func (m moves) resolve(check *checker) {
	for from, to := range m.symbols {
		name, method, isMethod := strings.Cut(from.name, ".")
		if !isMethod || check.all[from.path] == nil {
			continue
		}
		pkg, err := check.surface(from.path)
		if err != nil {
			continue
		}
		obj := pkg.Scope().Lookup(name)
		if obj == nil {
			continue
		}
		if named, ok := types.Unalias(obj.Type()).(*types.Named); ok {
			at := named.Obj()
			m.symbols[symbol{at.Pkg().Path(), at.Name() + "." + method}] = to
		}
	}
}

// call is a call of a method a rule moves.
type call struct {
	at *ast.CallExpr
	// receiver is what the method is called on, through is the way from it
	// to the value that has the method, when that one is embedded in it,
	// and address is set when that value is not the pointer the method
	// takes.
	receiver ast.Expr
	through  string
	address  bool
	to       symbol
}

// calls are the calls of methods the rules move. A method used without
// being called is left.
func (s *sheet) calls() []call {
	var calls []call
	called := map[*ast.SelectorExpr]bool{}
	ast.Inspect(s.file, func(n ast.Node) bool {
		if at, ok := n.(*ast.CallExpr); ok {
			if sel, isMethod := ast.Unparen(at.Fun).(*ast.SelectorExpr); isMethod {
				called[sel] = true
				if to, moves := s.movedMethod(sel); moves {
					calls = append(calls, s.callOf(at, sel, to))
				}
			}
		}
		if sel, ok := n.(*ast.SelectorExpr); ok && !called[sel] {
			if _, moves := s.movedMethod(sel); moves {
				s.leaveAt(sel.Sel, "a method used as a value")
			}
		}

		return true
	})

	return calls
}

// movedMethod is where the method sel names goes, false when it stays.
func (s *sheet) movedMethod(sel *ast.SelectorExpr) (symbol, bool) {
	f, ok := s.pkg.info.Uses[sel.Sel].(*types.Func)
	if !ok {
		return symbol{}, false
	}
	receiver := f.Signature().Recv()
	if receiver == nil {
		return symbol{}, false
	}
	named, ok := types.Unalias(elem(receiver.Type())).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return symbol{}, false
	}
	to, ok := s.moves.symbols[symbol{named.Obj().Pkg().Path(), named.Obj().Name() + "." + f.Name()}]
	if !ok {
		return symbol{}, false
	}

	return to, s.canImport(sel.Sel, to)
}

// elem is what t points to, or t.
func elem(t types.Type) types.Type {
	if p, ok := types.Unalias(t).(*types.Pointer); ok {
		return p.Elem()
	}

	return t
}

func (s *sheet) callOf(at *ast.CallExpr, sel *ast.SelectorExpr, to symbol) call {
	c := call{at: at, receiver: sel.X, to: to}
	selection := s.pkg.info.Selections[sel]
	if selection == nil {
		return c
	}
	value := selection.Recv()
	path := selection.Index()
	for _, field := range path[:len(path)-1] {
		fields, ok := elem(value).Underlying().(*types.Struct)
		if !ok {
			return c
		}
		c.through += "." + fields.Field(field).Name()
		value = fields.Field(field).Type()
	}
	f, ok := selection.Obj().(*types.Func)
	if !ok {
		return c
	}
	takes := f.Signature().Recv().Type()
	c.address = elem(takes) != takes && elem(value) == value

	return c
}

// turn makes a call of a method one of the function of the package called
// pkg: the receiver comes first, on a line of its own when the arguments
// have theirs.
func (s *sheet) turn(c call, pkg string) {
	before := pkg + "." + c.to.name + "("
	after := c.through
	lines := len(c.at.Args) > 0 && s.tokens.Line(c.at.Args[0].Pos()) > s.tokens.Line(c.at.Lparen)
	switch {
	case lines:
		before += "\n"
		after += ","
	case len(c.at.Args) > 0:
		after += ", "
	}
	if c.address {
		before += "&"
	}
	start := s.offset(c.receiver.Pos())
	s.edits = append(s.edits, edit{start: start, end: start, text: before})
	end := edit{
		start: s.offset(c.receiver.End()),
		end:   s.offset(c.at.Lparen) + 1,
		text:  after,
	}
	s.edits = append(s.edits, end)
}

// importFirst gives imports to a file that has none.
func (s *sheet) importFirst(added []string, names map[string]string) {
	lines := make([]string, 0, len(added))
	for _, path := range added {
		line := strconv.Quote(path)
		if name := names[path]; name != packageName(path) {
			line = name + " " + line
		}
		lines = append(lines, line)
	}
	text := "\n\nimport " + lines[0]
	if len(lines) > 1 {
		text = "\n\nimport (\n\t" + strings.Join(lines, "\n\t") + "\n)"
	}
	at := s.offset(s.file.Name.End())
	s.edits = append(s.edits, edit{start: at, end: at, text: text})
}
