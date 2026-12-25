package move

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// decisions is where ember keeps its decision records, which are history:
// one says what was decided with the names of its day.
const decisions = "99-decisions"

// pages rewrites the Go code in the module's Markdown: its blocks marked
// go, and code between backquotes. Such code is seldom whole, so its names
// are read without types: ui.Div is ember's when the code gives ui no
// other meaning.
func (r *run) pages(rules []Rule) error {
	names, err := markdown(r.dir)
	if err != nil {
		return err
	}
	for _, name := range names {
		if slices.Contains(aboutTheMoves, r.local(name)) {
			continue
		}
		source, unread := os.ReadFile(name)
		if unread != nil {
			return unread
		}
		p := &page{run: r, name: name, rules: rules}
		written, wrong := p.rewrite(source)
		if wrong != nil {
			return wrong
		}
		if p.references == 0 {
			continue
		}
		r.written[name] = written
		change := Change{File: r.local(name), References: p.references}
		r.report.Changed = append(r.report.Changed, change)
	}

	return nil
}

// markdown are the pages of the module in dir, those a tool keeps in a
// hidden folder left out but for the ones people write.
func markdown(dir string) ([]string, error) {
	var pages []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return enterPages(dir, path, d.Name())
		}
		if filepath.Ext(path) == ".md" {
			pages = append(pages, path)
		}

		return nil
	})

	return pages, err
}

// enterPages is enter for what is not Go code: it also skips decision
// records and what npm installs, and goes in the hidden folders people
// write in.
func enterPages(root, path, name string) error {
	if name == decisions || name == "node_modules" {
		return filepath.SkipDir
	}
	if slices.Contains([]string{".claude", ".github", ".hugo"}, name) {
		return nil
	}

	return enter(root, path, name)
}

// page is a page being rewritten.
type page struct {
	*run
	name       string
	rules      []Rule
	references int
}

// fence is an open block of code: its marks and its language.
type fence struct{ marks, language string }

// opened is the block line opens, or nil.
func opened(line string) *fence {
	trimmed := strings.TrimSpace(line)
	for _, mark := range []string{"`", "~"} {
		rest := strings.TrimLeft(trimmed, mark)
		marks := len(trimmed) - len(rest)
		if marks < 3 || strings.Contains(rest, "`") {
			continue
		}
		language, _, _ := strings.Cut(strings.TrimSpace(rest), " ")

		return &fence{marks: strings.Repeat(mark, marks), language: language}
	}

	return nil
}

func (f *fence) closedBy(line string) bool {
	trimmed := strings.TrimSpace(line)

	return strings.HasPrefix(trimmed, f.marks) && strings.Trim(trimmed, f.marks[:1]) == ""
}

func (p *page) rewrite(source []byte) ([]byte, error) {
	var out bytes.Buffer
	var block *fence
	var code bytes.Buffer
	start, number := 0, 0
	for line := range bytes.Lines(source) {
		number++
		switch {
		case block == nil:
			block = opened(string(line))
			start = number + 1
			if block != nil {
				out.Write(line)
				continue
			}
			out.Write(p.spans(line, number))
		case block.closedBy(string(line)):
			written, err := p.block(code.Bytes(), block.language, start)
			if err != nil {
				return nil, err
			}
			out.Write(written)
			out.Write(line)
			code.Reset()
			block = nil
		default:
			code.Write(line)
		}
	}
	out.Write(code.Bytes())

	return out.Bytes(), nil
}

// spans rewrites the code between backquotes of a line.
func (p *page) spans(line []byte, number int) []byte {
	var out bytes.Buffer
	for at := 0; ; {
		open := bytes.IndexByte(line[at:], '`')
		if open < 0 {
			out.Write(line[at:])
			return out.Bytes()
		}
		rest := line[at+open:]
		marks := len(rest) - len(bytes.TrimLeft(rest, "`"))
		size := bytes.Index(rest[marks:], rest[:marks])
		if size < 0 {
			out.Write(line[at:])
			return out.Bytes()
		}
		start := at + open + marks
		out.Write(line[at:start])
		s := p.snippet(line[start:start+size], number, start)
		s.move()
		out.Write(s.made())
		out.Write(rest[:marks])
		at = start + size + marks
	}
}

// block rewrites a block of code whose first line is number.
func (p *page) block(code []byte, language string, number int) ([]byte, error) {
	s := p.snippet(code, number, 0)
	if language != "go" {
		for _, ref := range s.references() {
			s.leave(ref, "in a block that is not Go")
		}

		return code, nil
	}
	s.whole = true
	s.move()

	return s.apply()
}

// snippet is a piece of Go code in a page: a block, or a span of a line.
type snippet struct {
	text
	page  *page
	words []word
	// whole is set for a block, which may have imports.
	whole bool
	// number and column are where the code starts in the page.
	number, column int
}

// word is a token of the code.
type word struct {
	at   int
	kind token.Token
	text string
}

// mention is a name a rule moves, qualified as its package is called:
// ui.Div.
type mention struct {
	start, end int
	from, to   symbol
	// receiver is what a method is called on.
	receiver string
}

func (p *page) snippet(code []byte, number, column int) *snippet {
	files := token.NewFileSet()
	file := files.AddFile(p.name, files.Base(), len(code))
	s := &snippet{
		text:   text{tokens: file, source: code},
		page:   p,
		number: number,
		column: column,
	}
	var words scanner.Scanner
	words.Init(file, code, func(token.Position, string) {}, 0) // "args…" is no Go, and reads well
	for {
		pos, kind, text := words.Scan()
		if kind == token.EOF {
			return s
		}
		s.words = append(s.words, word{at: file.Offset(pos), kind: kind, text: text})
	}
}

// references are the names the rules move in the code.
func (s *snippet) references() []mention {
	var found []mention
	for i := range s.words {
		if i+2 >= len(s.words) || !s.names(i) || s.words[i+1].kind != token.PERIOD {
			continue
		}
		name := s.words[i+2]
		for _, r := range s.page.rules {
			if s.words[i].text != packageName(r.From) || r.Names[name.text] == "" {
				continue
			}
			m := mention{
				start: s.words[i].at,
				end:   name.at + len(name.text),
				from:  symbol{r.From, name.text},
				to:    symbol{r.To, r.Names[name.text]},
			}
			found = append(found, m)
		}
	}

	return found
}

// methods are the methods the rules move, called on a name: n.SetStyle(…).
// On anything else, without types, there is no telling where the receiver
// begins, and it is left.
func (s *snippet) methods() []mention {
	var found []mention
	for i := 2; i < len(s.words); i++ {
		name := s.words[i]
		if name.kind != token.IDENT || s.words[i-1].kind != token.PERIOD {
			continue
		}
		for _, r := range s.page.rules {
			to, moves := r.methods()[name.text]
			on := s.words[i-2]
			if !moves || on.text == packageName(r.To) || r.others(on.text, name.text) {
				continue
			}
			m := mention{
				start:    on.at,
				end:      name.at + len(name.text),
				from:     symbol{r.From, name.text},
				to:       symbol{r.To, to},
				receiver: on.text,
			}
			if !s.names(i-2) || i+2 >= len(s.words) || s.words[i+1].kind != token.LPAREN {
				s.leaveMethod(name)
				continue
			}
			m.end = s.words[i+1].at + 1
			if s.words[i+2].kind != token.RPAREN {
				m.receiver += ", "
			}
			found = append(found, m)
		}
	}

	return found
}

// names reports a word that is a name by itself, not one of something
// else's: ui in ui.Div, not in x.ui.
func (s *snippet) names(i int) bool {
	return s.words[i].kind == token.IDENT && (i == 0 || s.words[i-1].kind != token.PERIOD)
}

// means reports name used in the code for something else than a package:
// by itself, or given a meaning.
func (s *snippet) means(name string) bool {
	for i, w := range s.words {
		if w.text != name || !s.names(i) {
			continue
		}
		if i+1 == len(s.words) || s.words[i+1].kind != token.PERIOD {
			return true
		}
	}

	return false
}

// move rewrites the names the rules move, and the imports of code that has
// some.
func (s *snippet) move() {
	refs := slices.Concat(s.references(), s.methods())
	specs := s.specs()
	names := map[string]string{}
	var added []string
	moved := 0
	for _, ref := range refs {
		if from := packageName(ref.from.path); ref.receiver == "" && s.means(from) && len(specs) == 0 {
			s.leave(ref, from+" is something else in this code")
			continue
		}
		if names[ref.to.path] == "" {
			name, isNew := s.called(ref.to.path, specs)
			names[ref.to.path] = name
			if isNew {
				added = append(added, ref.to.path)
			}
		}
		name := names[ref.to.path]
		if s.means(name) {
			s.leave(ref, name+" is something else in this code")
			continue
		}
		e := edit{start: ref.start, end: ref.end, text: name + "." + ref.to.name}
		if ref.receiver != "" {
			e.text += "(" + ref.receiver
		}
		s.edits = append(s.edits, e)
		moved++
	}
	if len(specs) > 0 {
		kept := slices.Clone(specs)
		if moved > 0 {
			kept = s.kept(specs, refs)
		}
		moved += s.relocate(kept)
		s.reimport(specs, kept, added, names)
	}
	s.page.references += moved
}

// relocate gives the imports of a folder that moves their new path, and
// their uses the package's new name. It says how many places changed.
func (s *snippet) relocate(kept []spec) int {
	changed := 0
	for i := range kept {
		to, moves := s.page.moves.folder(kept[i].path)
		if !moves {
			continue
		}
		if slices.ContainsFunc(kept, func(other spec) bool { return other.path == to }) {
			s.leaveAt(s.offset(kept[i].Path.Pos()), short(kept[i].path), "the code imports "+short(to)+" too")
			continue
		}
		old, name := packageName(kept[i].path), packageName(to)
		kept[i].path = to
		kept[i].text = strconv.Quote(to)
		changed++
		if kept[i].Name != nil {
			kept[i].text = kept[i].Name.Name + " " + kept[i].text
			continue
		}
		if name == old {
			continue
		}
		if s.means(name) {
			name = "ember" + name
			kept[i].text = name + " " + kept[i].text
		}
		for w := range s.words {
			if s.words[w].text == old && s.qualifies(w) {
				start := s.words[w].at
				s.edits = append(s.edits, edit{start: start, end: start + len(old), text: name})
				changed++
			}
		}
	}

	return changed
}

// qualifies reports a word that is a package's name before one of its own.
func (s *snippet) qualifies(i int) bool {
	return i+1 < len(s.words) && s.names(i) && s.words[i+1].kind == token.PERIOD
}

// called is what the code calls the package at path, and whether it has
// yet to import it.
func (s *snippet) called(path string, specs []spec) (string, bool) {
	name := packageName(path)
	taken := false
	for _, i := range specs {
		called := packageName(i.path)
		if i.Name != nil {
			called = i.Name.Name
		}
		if i.path == path {
			return called, false
		}
		taken = taken || called == name
	}
	if taken {
		name = "ember" + name
	}

	return name, true
}

// specs are the imports of the code, none when it has none to read.
func (s *snippet) specs() []spec {
	if !s.whole {
		return nil
	}
	file := s.parsed("")
	if file == nil {
		file = s.parsed("package p; ")
	}
	if file == nil {
		return nil
	}
	var specs []spec
	for _, decl := range file.Decls {
		in, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, d := range in.Specs {
			i, isImport := d.(*ast.ImportSpec)
			if !isImport {
				continue
			}
			if path, wrong := strconv.Unquote(i.Path.Value); wrong == nil {
				specs = append(specs, spec{ImportSpec: i, in: in, path: path})
			}
		}
	}

	return specs
}

// parsed is the code read as a file up to its imports, with before put
// before it, nil when it is none.
func (s *snippet) parsed(before string) *ast.File {
	files := token.NewFileSet()
	source := append([]byte(before), s.source...)
	file, err := parser.ParseFile(files, "", source, parser.ImportsOnly|parser.ParseComments)
	if err != nil {
		return nil
	}
	s.tokens = files.File(file.FileStart)
	s.before = len(before)

	return file
}

// kept are the imports the code still uses once refs have moved.
func (s *snippet) kept(specs []spec, refs []mention) []spec {
	left := map[string]int{}
	for i := range s.words {
		if s.qualifies(i) {
			left[s.words[i].text]++
		}
	}
	gone := map[string]bool{}
	for _, ref := range refs {
		if ref.receiver != "" {
			continue
		}
		name := packageName(ref.from.path)
		left[name]--
		gone[ref.from.path] = left[name] == 0
	}

	return slices.DeleteFunc(slices.Clone(specs), func(i spec) bool { return gone[i.path] })
}

// leave reports ref, at its place in the page.
func (s *snippet) leave(ref mention, why string) {
	at := ref.start
	if ref.receiver == "" {
		at += bytes.IndexByte(s.source[at:], '.') + 1
	}
	s.leaveAt(at, ref.from.name, why)
}

func (s *snippet) leaveMethod(name word) {
	s.leaveAt(name.at, name.text, "a method, not called on a name")
}

// leaveAt reports name, at its place in the page.
func (s *snippet) leaveAt(at int, name, why string) {
	before := s.source[:at]
	line := bytes.Count(before, []byte("\n"))
	column := at - bytes.LastIndexByte(before, '\n')
	if line == 0 {
		column += s.column
	}
	left := Left{
		File:   s.page.local(s.page.name),
		Line:   s.number + line,
		Column: column,
		Name:   name,
		Why:    why,
	}
	s.page.report.Left = append(s.page.report.Left, left)
}
