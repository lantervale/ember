package css

type sheet struct{ of *ctx }

func (s *sheet) first() *ctx {
	s.of.run()
	return s.of
}

var ranks, ranked = map[string]int{}, true
