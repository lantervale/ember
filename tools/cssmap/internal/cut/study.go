package cut

import (
	"maps"
	"slices"
)

// Study is a package held against a plan.
type Study struct {
	*Package

	Plan *Plan
	// methods are those of each type.
	methods map[*Decl][]*Decl
}

// NewStudy holds pkg against plan.
func NewStudy(pkg *Package, plan *Plan) *Study {
	s := &Study{
		Package: pkg,
		Plan:    plan,
		methods: map[*Decl][]*Decl{},
	}
	for _, d := range pkg.Decls {
		if d.Of != nil {
			s.methods[d.Of] = append(s.methods[d.Of], d)
		}
	}

	return s
}

// Side tells what a file holds.
type Side string

// The sides.
const (
	// Free is a file that names no token.
	Free Side = "token-free"
	// Readers is a file with tokens, and nothing of the engine.
	Readers Side = "readers"
	// Leak is a file with tokens only where the engine is named too.
	Leak Side = "engine, token leak"
	// Both is a file with declarations that only read and others that name
	// the engine.
	Both Side = "both"
)

// Side is the side of f.
func (s *Study) Side(f File) Side {
	if f.TokenFree {
		return Free
	}

	reads, runs := false, false
	for _, d := range s.in(f.Name) {
		switch {
		case d.Engine:
			runs = true
		case d.Token:
			reads = true
		}
	}

	switch {
	case !runs:
		return Readers
	case !reads:
		return Leak
	}

	return Both
}

func (s *Study) in(file string) []*Decl {
	var decls []*Decl
	for _, d := range s.Decls {
		if d.File == file {
			decls = append(decls, d)
		}
	}

	return decls
}

// Stop is what keeps a file from its home.
type Stop struct {
	// Leaves is how many of its declarations go to another home, and Stay
	// how many follow it.
	Leaves, Stay int
	// Parted are the types whose methods it holds, that go elsewhere.
	Parted []string
	// Names are the files whose declarations its own name and may not, by
	// the home of those.
	Names map[Home][]string
	// Internal are the internal packages it may not import from there.
	Internal []string
}

// Stop is what keeps the file from its home, told of the declarations that
// follow it there.
func (s *Study) Stop(file string) Stop {
	home := s.Plan.Place(file)
	stop := Stop{Names: map[Home][]string{}}
	for _, d := range s.in(file) {
		if s.Plan.Of(d) != home {
			stop.Leaves++
			continue
		}
		stop.Stay++

		if s.Plan.Parted(d) {
			stop.Parted = insert(stop.Parted, d.Of.Name)
		}
		for _, n := range d.Names {
			if s.Plan.Stops(d, n) {
				to := s.Plan.Of(n)
				stop.Names[to] = insert(stop.Names[to], n.File)
			}
		}
		if slices.Contains(s.Plan.Outside, home) {
			for _, name := range d.Internal {
				stop.Internal = insert(stop.Internal, name)
			}
		}
	}

	return stop
}

// insert is sorted with name in it once.
func insert(sorted []string, name string) []string {
	at, found := slices.BinarySearch(sorted, name)
	if found {
		return sorted
	}

	return slices.Insert(sorted, at, name)
}

// Edge is what the declarations of one home name of another's.
type Edge struct {
	From, To Home
	Allowed  bool
	// Count is how many times a declaration names another, and Names what
	// is named, the most named first.
	Count int
	Names []string
}

// Edges are the edges between the homes, constants and what is unplaced
// left out: those the layout refuses first, the largest first.
func (s *Study) Edges() []Edge {
	type pair struct{ from, to Home }
	named := map[pair]map[string]int{}
	for _, d := range s.Decls {
		for _, n := range d.Names {
			p := pair{s.Plan.Of(d), s.Plan.Of(n)}
			if p.from == p.to || n.Constant || p.from == Unplaced || p.to == Unplaced {
				continue
			}
			if named[p] == nil {
				named[p] = map[string]int{}
			}
			named[p][n.Name]++
		}
	}

	var edges []Edge
	for p, names := range named {
		e := Edge{
			From:    p.from,
			To:      p.to,
			Allowed: s.Plan.Allows(p.from, p.to),
			Names:   mostFirst(names),
		}
		for _, times := range names {
			e.Count += times
		}
		edges = append(edges, e)
	}
	slices.SortFunc(edges, func(a, b Edge) int {
		if a.Allowed != b.Allowed {
			if b.Allowed {
				return -1
			}
			return 1
		}
		return b.Count - a.Count
	})

	return edges
}

// mostFirst are the names counted, the largest count first.
func mostFirst(counted map[string]int) []string {
	names := slices.Sorted(maps.Keys(counted))
	slices.SortStableFunc(names, func(a, b string) int { return counted[b] - counted[a] })

	return names
}

// Knot is a group of declarations that name each other in a circle, a type
// and its methods being one: none can leave the package without the rest.
type Knot struct {
	Decls []*Decl
	Files []string
	// Homes counts the declarations by where they are to go, those
	// unplaced left out.
	Homes map[Home]int
	// Hinges are the types that hold it together, the one to loosen first
	// ahead.
	Hinges []Hinge
}

// Hinge is a type whose methods tie a knot. Were they functions, and those
// of the hinges before it, the largest knot left would hold Left
// declarations.
type Hinge struct {
	Type string
	Left int
}

// loosened is the size under which a knot is left as it is.
const loosened = 20

// Knots are the knots across several homes, the largest first.
func (s *Study) Knots() []Knot {
	var knots []Knot
	for _, group := range Cycles(s.Decls, s.bound(nil)) {
		k := Knot{Decls: group, Homes: map[Home]int{}}
		for _, d := range group {
			k.Files = insert(k.Files, d.File)
			if home := s.Plan.Of(d); home != Unplaced {
				k.Homes[home]++
			}
		}
		if len(k.Homes) < 2 {
			continue
		}
		k.Hinges = s.hinges(group)
		knots = append(knots, k)
	}

	return knots
}

// bound gives what must go where a declaration goes: what it names, and
// for a type its methods, but those of loose.
func (s *Study) bound(loose []*Decl) func(*Decl) []*Decl {
	return func(d *Decl) []*Decl {
		if slices.Contains(loose, d) {
			return d.Names
		}

		return slices.Concat(d.Names, s.methods[d])
	}
}

// hinges are the types to loosen in group, the best first, until what is
// left is small or no type helps.
func (s *Study) hinges(group []*Decl) []Hinge {
	var hinges []Hinge
	var loose []*Decl
	left := len(group)
	for len(hinges) == 0 || left > loosened {
		var best *Decl
		for _, d := range group {
			if len(s.methods[d]) == 0 || slices.Contains(loose, d) {
				continue
			}
			if n := s.largest(group, append(slices.Clone(loose), d)); n < left {
				best, left = d, n
			}
		}
		if best == nil {
			break
		}
		loose = append(loose, best)
		hinges = append(hinges, Hinge{Type: best.Name, Left: left})
	}

	return hinges
}

// largest is the size of the largest knot inside group once the types of
// loose are apart from their methods.
func (s *Study) largest(group, loose []*Decl) int {
	next := s.bound(loose)
	within := func(d *Decl) []*Decl {
		return slices.DeleteFunc(slices.Clone(next(d)), func(n *Decl) bool { return !slices.Contains(group, n) })
	}

	parts := Cycles(group, within)
	if len(parts) == 0 {
		return 1
	}

	return len(parts[0])
}

// FileCycles are the files that reach each other, whatever their homes.
func (s *Study) FileCycles() [][]string {
	next := s.files(func(_, _ *Decl) bool { return true })

	return Cycles(s.names(func(string) bool { return true }), next)
}

// Sets are the files of a home, by how they can go once nothing stops them.
type Sets struct {
	// Together are those that reach each other by what stays with them, the
	// largest group first.
	Together [][]string
	Alone    []string
}

// Sets are those of home.
func (s *Study) Sets(home Home) Sets {
	next := s.files(func(d, n *Decl) bool {
		return !n.Constant && s.Plan.Of(d) == home && s.Plan.Of(n) == home &&
			s.Plan.Files[d.File] == home && s.Plan.Files[n.File] == home
	})
	names := s.names(func(file string) bool { return s.Plan.Files[file] == home })

	together := Cycles(names, next)
	for _, group := range together {
		slices.Sort(group)
	}
	alone := slices.DeleteFunc(names, func(file string) bool {
		return slices.ContainsFunc(together, func(group []string) bool { return slices.Contains(group, file) })
	})

	return Sets{Together: together, Alone: alone}
}

func (s *Study) names(keep func(string) bool) []string {
	var names []string
	for _, f := range s.Files {
		if keep(f.Name) {
			names = append(names, f.Name)
		}
	}

	return names
}

// files gives the files a file reaches, by the names keep keeps.
func (s *Study) files(keep func(d, n *Decl) bool) func(string) []string {
	reached := map[string][]string{}
	bound := s.bound(nil)
	for _, d := range s.Decls {
		for _, n := range bound(d) {
			if n.File != d.File && keep(d, n) {
				reached[d.File] = insert(reached[d.File], n.File)
			}
		}
	}

	return func(file string) []string { return reached[file] }
}

// Ready are the files that can go to their home today: all they hold goes
// there, nothing stops it, and all they name is in files that can too.
func (s *Study) Ready() []string {
	ready := map[string]bool{}
	for _, f := range s.Files {
		stop := s.Stop(f.Name)
		free := stop.Leaves == 0 && len(stop.Parted)+len(stop.Names)+len(stop.Internal) == 0
		ready[f.Name] = free && s.Plan.Place(f.Name) != Unplaced
	}

	bound := s.bound(nil)
	for changed := true; changed; {
		changed = false
		for _, d := range s.Decls {
			held := slices.ContainsFunc(bound(d), func(n *Decl) bool { return !n.Constant && !ready[n.File] })
			if ready[d.File] && held {
				ready[d.File] = false
				changed = true
			}
		}
	}

	return s.names(func(file string) bool { return ready[file] })
}
