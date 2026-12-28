package move

import "go/ast"

// respell rewrites the calls of the methods written another way, n.SetID(id) to
// n.SetAttr("id", id), and gives how many it did.
func (s *sheet) respell() int {
	turned := 0
	called := map[*ast.SelectorExpr]bool{}
	round := map[*ast.CallExpr]*ast.CallExpr{}
	ast.Inspect(s.file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			sel, isMethod := ast.Unparen(n.Fun).(*ast.SelectorExpr)
			if !isMethod {
				break
			}
			if on, isCall := ast.Unparen(sel.X).(*ast.CallExpr); isCall {
				round[on] = n
			}
			if spelling, is := known(s, sel, s.moves.respelled); is {
				called[sel] = true
				turned++
				s.spell(n, sel, spelling, round[n])
			}
		case *ast.SelectorExpr:
			if _, is := known(s, n, s.moves.respelled); is && !called[n] {
				s.leaveAt(n.Sel, "a method used as a value")
			}
		}

		return true
	})

	return turned
}

// spell writes call, of the method sel names, as spelling has it. The call round it, on what
// it gives, goes where spelling makes that needless.
func (s *sheet) spell(call *ast.CallExpr, sel *ast.SelectorExpr, spelling Spelling, round *ast.CallExpr) {
	s.edits = append(s.edits, edit{
		start: s.offset(sel.Sel.Pos()),
		end:   s.offset(sel.Sel.End()),
		text:  spelling.Method,
	})

	if spelling.First != "" {
		first := spelling.First
		if len(call.Args) > 0 {
			first += ", "
		}
		after := s.offset(call.Lparen) + 1
		s.edits = append(s.edits, edit{start: after, end: after, text: first})
	}

	if round == nil || spelling.Without == "" {
		return
	}
	if last, ok := round.Fun.(*ast.SelectorExpr); ok && last.Sel.Name == spelling.Without {
		s.edits = append(s.edits, edit{start: s.offset(last.X.End()), end: s.offset(round.End())})
	}
}

// listByHand lists the uses of the methods a person turns.
func (s *sheet) listByHand() {
	ast.Inspect(s.file, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if instead, is := known(s, sel, s.moves.byHand); is {
			s.leaveAt(sel.Sel, "by hand: "+instead)
		}

		return true
	})
}

// known is what methods has of the method sel names.
func known[T any](s *sheet, sel *ast.SelectorExpr, methods map[symbol]T) (T, bool) {
	var none T
	method, ok := s.methodOf(sel)
	if !ok {
		return none, false
	}
	what, ok := methods[method]

	return what, ok
}
