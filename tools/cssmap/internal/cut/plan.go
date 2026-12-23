package cut

import "slices"

// Home is a package a part of today's package is destined to.
type Home string

// Unplaced is the home of what is in a file the plan does not place yet.
const Unplaced = "unplaced"

// Plan is where the declarations go, and what the layout allows there.
type Plan struct {
	// Homes are the homes, in the order they are told.
	Homes []Home
	// Files are the home of each file.
	Files map[string]Home
	// Decls are the homes of the declarations that do not follow their
	// file.
	Decls map[string]Home
	// Language is the home of what names a token, whatever its file's.
	Language Home
	// Imports are the homes each home may import.
	Imports map[Home][]Home
	// Outside are the homes that may import no internal package.
	Outside []Home
}

// Of is the home of d.
func (p *Plan) Of(d *Decl) Home {
	if h, ok := p.Decls[d.Name]; ok {
		return h
	}
	if d.Token {
		return p.Language
	}

	return p.Place(d.File)
}

// Place is the home of file, Unplaced when it has none yet.
func (p *Plan) Place(file string) Home {
	if home, ok := p.Files[file]; ok {
		return home
	}

	return Unplaced
}

// Allows reports whether what is in from may name what is in to. Nothing
// is refused of what is unplaced.
func (p *Plan) Allows(from, to Home) bool {
	if from == Unplaced || to == Unplaced {
		return true
	}

	return from == to || slices.Contains(p.Imports[from], to)
}

// Stops reports whether d naming n keeps the two from their homes. A
// constant stops nothing: each home can have its own.
func (p *Plan) Stops(d, n *Decl) bool {
	return !n.Constant && !p.Allows(p.Of(d), p.Of(n))
}

// Parted reports whether d is a method going elsewhere than its type,
// which Go refuses.
func (p *Plan) Parted(d *Decl) bool {
	if d.Of == nil {
		return false
	}
	method, kind := p.Of(d), p.Of(d.Of)

	return method != kind && method != Unplaced && kind != Unplaced
}

// Homeless are the files of pkg the plan gives no home.
func (p *Plan) Homeless(pkg *Package) []string {
	var homeless []string
	for _, f := range pkg.Files {
		if p.Place(f.Name) == Unplaced {
			homeless = append(homeless, f.Name)
		}
	}

	return homeless
}

// Gone are the files the plan gives a home that pkg does not have.
func (p *Plan) Gone(pkg *Package) []string {
	there := map[string]bool{}
	for _, f := range pkg.Files {
		there[f.Name] = true
	}

	var gone []string
	for name := range p.Files {
		if !there[name] {
			gone = append(gone, name)
		}
	}
	slices.Sort(gone)

	return gone
}
