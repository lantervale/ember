package move

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"strings"
)

// onBeside rewrites the calls of the methods that are now called on a value beside what they
// were called on, n.Box() to doc.BorderBox(n), and gives how many it did. A call where no such
// value is at hand, or more than one, is left.
func (s *sheet) onBeside() int {
	turned := 0
	called := map[*ast.SelectorExpr]bool{}
	ast.Inspect(s.file, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			sel, isMethod := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			to, goes := s.goesBeside(sel, isMethod)
			if goes {
				called[sel] = true
				turned += s.callBeside(call, sel, to)
			}
		}
		if sel, ok := n.(*ast.SelectorExpr); ok && !called[sel] {
			if _, goes := s.goesBeside(sel, true); goes {
				s.leaveAt(sel.Sel, "a method used as a value")
			}
		}

		return true
	})

	return turned
}

func (s *sheet) goesBeside(sel *ast.SelectorExpr, isMethod bool) (symbol, bool) {
	if !isMethod {
		return symbol{}, false
	}
	method, ok := s.methodOf(sel)
	if !ok {
		return symbol{}, false
	}
	to, goes := s.moves.onBeside[method]

	return to, goes
}

// callBeside leaves the receiver of call where it stands, so that what is in it may be
// rewritten too, and puts the new call round it. It gives how many calls it turned.
func (s *sheet) callBeside(call *ast.CallExpr, sel *ast.SelectorExpr, to symbol) int {
	kind, method, _ := strings.Cut(to.name, ".")
	beside := s.beside(call, symbol{to.path, kind})
	if len(beside) == 0 {
		s.leaveAt(sel.Sel, fmt.Sprintf("no %s is at hand", kind))
		return 0
	}
	if len(beside) > 1 {
		s.leaveAt(sel.Sel, fmt.Sprintf("more than one %s is at hand: %s", kind, strings.Join(beside, ", ")))
		return 0
	}

	s.edits = append(s.edits, edit{
		start: s.offset(call.Pos()),
		end:   s.offset(sel.X.Pos()),
		text:  beside[0] + "." + method + "(",
	})
	s.edits = append(s.edits, edit{
		start: s.offset(sel.X.End()),
		end:   s.offset(call.End()),
		text:  ")",
	})

	return 1
}

// beside are the values of type kind, or pointers to one, at hand where at stands: the
// variables there, else the fields of these.
func (s *sheet) beside(at ast.Expr, kind symbol) []string {
	var variables, fields []string
	seen := map[string]bool{}
	for scope := s.pkg.types.Scope().Innermost(at.Pos()); scope != nil; scope = scope.Parent() {
		for _, name := range scope.Names() {
			_, found := scope.LookupParent(name, at.Pos())
			v, isVariable := found.(*types.Var)
			if !isVariable || seen[name] || name == "_" {
				continue
			}
			seen[name] = true
			if isOf(v.Type(), kind) {
				variables = append(variables, name)
				continue
			}
			for _, field := range s.fieldsOf(v.Type(), kind) {
				fields = append(fields, name+"."+field)
			}
		}
	}
	if len(variables) > 0 {
		slices.Sort(variables)
		return variables
	}
	slices.Sort(fields)

	return fields
}

// fieldsOf are the fields of the struct t, or t points to, that are of type kind and may be
// named here.
func (s *sheet) fieldsOf(t types.Type, kind symbol) []string {
	of, isStruct := elem(t).Underlying().(*types.Struct)
	if !isStruct {
		return nil
	}

	var fields []string
	for f := range of.Fields() {
		if isOf(f.Type(), kind) && (f.Exported() || f.Pkg() == s.pkg.types) {
			fields = append(fields, f.Name())
		}
	}

	return fields
}

func isOf(t types.Type, kind symbol) bool {
	named, ok := types.Unalias(elem(t)).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}

	return named.Obj().Pkg().Path() == kind.path && named.Obj().Name() == kind.name
}
