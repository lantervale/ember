package ui

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/cull"
	"github.com/lantervale/ember/ui/internal/kept"
)

// randomBox is an element of a random page: its style, the one it takes while it is changed,
// and what it holds. One of a kind is a link or an input of that type, and holds no other.
type randomBox struct {
	kind    string
	styles  []string
	changed string
	text    string
	kids    []*randomBox
}

// randomStep is one thing done to a random page: a scroll of the page, or a scroll of, a change
// to or the pointer over one of its elements.
type randomStep struct {
	what string
	at   int
	by   float32
}

type randomPage struct {
	root   *randomBox
	steps  []randomStep
	framed bool
}

//nolint:gochecknoglobals // a table of the maker
var randomStyles = []string{
	"position: relative", "position: relative; z-index: 1", "position: relative; z-index: -1; top: 6px",
	"position: absolute", "position: absolute; top: 5px; left: 30px; width: 40px; height: 25px",
	"position: absolute; right: -10px; bottom: -8px; width: 20px; height: 20px; z-index: 2",
	"position: sticky; top: 0", "position: sticky; bottom: 4px; z-index: 1",
	"position: fixed; top: 12px; right: 8px; width: 60px; height: 18px",
	"transform: rotate(4deg)", "transform: translate(12px, -7px)", "transform: scale(1.25)", "will-change: transform",
	"opacity: 0.6", "clip-path: inset(3px round 8px)", "clip-path: circle(40px)",
	"overflow: auto; height: 60px", "overflow: hidden; height: 45px", "overflow: hidden; border-radius: 14px",
	"display: flex; gap: 6px", "display: inline-block; width: 90px", "float: left; width: 70px", "columns: 2",
	"padding: 0 9px", "padding: 14px 3px", "border: 3px solid teal", "outline: 2px solid red", "margin: 10px -6px",
	"box-shadow: 0 12px 6px gray", "text-shadow: 0 20px 0 gold", "line-height: 40px", "height: 0", "width: 5px",
	"transition: transform 0.2s linear", "transition: all 0.1s linear",
	"animation: slide 0.4s linear infinite alternate", "animation: fade 0.4s linear infinite alternate",
	"background: linear-gradient(red, blue)", "color: crimson", "font-size: 21px",
}

//nolint:gochecknoglobals // a table of the maker
var randomChanges = []string{
	"transform: translate(12px, 5px)", "transform: rotate(9deg)",
	"background: gold", "color: blue", "opacity: 0.4", "transform: translateY(9px)", "box-shadow: 0 9px 0 lime",
	"outline: 3px solid blue", "height: 80px", "display: none", "position: relative; z-index: 3", "visibility: hidden",
	"transition: background-color 0.1s; background-color: plum", "text-shadow: 0 -40px 0 lime",
}

// randomReaders are what makes an element read the page under it: a page has few, and most out of view.
//
//nolint:gochecknoglobals // a table of the maker
var randomReaders = []string{
	"backdrop-filter: invert(1)", "backdrop-filter: blur(3px)", "mix-blend-mode: difference",
	"position: relative; z-index: 1; backdrop-filter: sepia(1)", "mix-blend-mode: multiply; box-shadow: 0 30px 0 gold",
}

// newRandomPageOfReaders is newRandomPage with readers among its elements and its changes.
func newRandomPageOfReaders(seed uint64) *randomPage {
	p := newRandomPage(seed)
	r := rand.New(rand.NewPCG(seed, 1951))
	one := func() string { return randomReaders[r.IntN(len(randomReaders))] }

	var among func(b *randomBox)
	among = func(b *randomBox) {
		if r.IntN(12) == 0 {
			b.styles = append(b.styles, one())
		}
		if r.IntN(12) == 0 {
			b.changed = one()
		}
		for _, k := range b.kids {
			among(k)
		}
	}
	for _, b := range p.root.kids {
		among(b)
	}

	return p
}

func newRandomPage(seed uint64) *randomPage {
	r := rand.New(rand.NewPCG(seed, 1957))
	one := func(of []string) string { return of[r.IntN(len(of))] }
	boxes := 0

	var grown func(depth int) *randomBox
	grown = func(depth int) *randomBox {
		boxes++
		b := &randomBox{changed: one(randomChanges)}
		for range r.IntN(3) {
			b.styles = append(b.styles, one(randomStyles))
		}
		if r.IntN(3) == 0 {
			b.styles = append(b.styles, "background: "+one([]string{"#fd8", "#8df", "rgb(0 200 0 / 0.4)"}))
		}
		if r.IntN(3) > 0 {
			long := "a line that is long enough to take two of them in all"
			b.text = one([]string{"a word", "a few words more of it", "x", long})
		}
		if r.IntN(5) == 0 {
			b.kind = one([]string{"link", "link", "range", "checkbox", "text"})
		}
		if depth < 4 && b.kind == "" {
			for range r.IntN(4) {
				b.kids = append(b.kids, grown(depth+1))
			}
		}

		return b
	}

	p := &randomPage{root: &randomBox{}, framed: seed%2 == 1}
	for range 6 + r.IntN(5) {
		p.root.kids = append(p.root.kids, grown(0))
	}
	for range 4 + r.IntN(8) {
		what := one([]string{"scroll", "scroll", "scroll", "inner", "change", "change", "wait", "hover", "hover", "hover"})
		step := randomStep{what: what}
		step.at, step.by = r.IntN(boxes), float32(r.IntN(1200))/4
		p.steps = append(p.steps, step)
	}

	return p
}

func (b *randomBox) element() *Node {
	switch b.kind {
	case "":
		return Div()
	case "link":
		return A()
	default:
		return Input(Attr("type", b.kind))
	}
}

// wrongFrame is what the first wrong frame of p was, or the panic: empty for none. Each is
// held to a whole paint and to one that culls nothing.
func (p *randomPage) wrongFrame() string {
	wrong := ""
	p.play(func(what string) {
		if wrong == "" {
			wrong = what
		}
	})

	return wrong
}

// play plays p and tells report of each wrong frame, and of a panic, which ends it.
func (p *randomPage) play(report func(what string)) {
	step := "the start"
	say := func(what string) { report(step + ": " + what[:min(len(what), 300)]) }
	defer func() {
		if e := recover(); e != nil {
			say(fmt.Sprint("panics: ", e))
		}
	}()
	keptBack, cullBack := kept.Set(kept.Check, say), cull.Set(cull.Check, say)
	defer cullBack()
	defer keptBack()

	page := usualDocument(ScrollingViewport(), sheetText(`
		@keyframes slide { to { transform: translate(20px, 5px); } }
		@keyframes fade { to { opacity: 0.3; } }
		body { margin: 0; }
		.end { height: 500px; }
		a:hover { color: red; }
	`))
	var nodes []*Node
	var boxes []*randomBox
	var build func(b *randomBox) *Node
	build = func(b *randomBox) *Node {
		n := b.element()
		n.SetAttr("style", strings.Join(b.styles, "; "))
		nodes, boxes = append(nodes, n), append(boxes, b)
		if b.text != "" && dom.TagOf(n) != dom.Input {
			n.Append(dom.NewText(b.text))
		}
		for _, k := range b.kids {
			n.Append(build(k))
		}

		return n
	}
	page.Body().Append(build(p.root), Div(Class("end")))

	shown := page
	if p.framed {
		shown = usualDocument(sheetText(`
			body { margin: 0; }
			iframe { display: block; border: 0; width: 300px; height: 240px; }
		`))
		shown.Body().Append(Iframe(page))
	}
	win := platform.NewWindow(platform.Size(300, 240))
	win.Add(shown)
	w := ember.New().AddEntities(win)
	win.Input().SetMouse(geom.V2(299, 239))
	w.RunFrames(3)

	for i, s := range p.steps {
		step = fmt.Sprint("step ", i, ", ", s)
		at := s.at % len(nodes)
		switch s.what {
		case "scroll":
			ScrollTo(page, page.HTML(), geom.V2(0, s.by))
		case "inner":
			shown := page.scroller(nodes[at]) != nil
			if shown && strings.Contains(strings.Join(boxes[at].styles, ""), "overflow") {
				ScrollTo(page, nodes[at], geom.V2(0, float32(int(s.by)%40)))
			}
		case "change":
			styles := strings.Join(boxes[at].styles, "; ")
			if now, _ := nodes[at].Attr("style"); now == styles {
				styles += "; " + boxes[at].changed
			}
			nodes[at].SetAttr("style", styles)
		case "hover":
			hoverOver(win, nodes[at])
		}
		w.RunFrames(3)
		if n := readerUnread(page, nodes); n >= 0 && len(draw.PassesFor(w, win)) == 0 {
			say(fmt.Sprint("element ", n, " reads the page and is in view, and the page is no picture for it"))
		}
	}
}

// readerUnread is the first of nodes that reads what is under it and stands in view of page, by where its box
// is on the screen, -1 for none. A whole paint asks where they are as a kept one does, and would be wrong alike.
func readerUnread(page *Document, nodes []*Node) int {
	view := geom.Rect{W: 300, H: 240}
	for i, n := range nodes {
		st := dom.Data(n).Shown
		if st == nil || page.boxOf(n) == nil || !st.Visible {
			continue
		}
		if st.BlendMode == computed.BlendNormal && len(st.BackdropFilters) == 0 || !st.ClipPath.None() {
			continue
		}
		seen := draw.Intersect(dom.BorderBoxOf(n), view)
		for up := dom.ParentOf(n); up != nil && up != page.Body(); up = dom.ParentOf(up) {
			if b := page.boxOf(up); b != nil && b.Group {
				seen = geom.Rect{} // it reads its group, not the page
			}
			if o := dom.Data(up).Shown.Overflow; o.Width != computed.Visible || o.Height != computed.Visible {
				seen = draw.Intersect(seen, dom.BorderBoxOf(up))
			}
		}
		if seen.W > 1 && seen.H > 1 {
			return i
		}
	}

	return -1
}

// shrunk is p less all that it is wrong without.
func (p *randomPage) shrunk() *randomPage {
	still := func() bool { return p.wrongFrame() != "" }
	for again := true; again; {
		again = false
		for i := len(p.steps) - 1; i >= 0; i-- {
			was := p.steps
			if p.steps = slices.Delete(slices.Clone(was), i, i+1); still() {
				again = true
				continue
			}
			p.steps = was
		}
		var less func(b *randomBox)
		less = func(b *randomBox) {
			for i := len(b.kids) - 1; i >= 0; i-- {
				was := b.kids
				if b.kids = slices.Delete(slices.Clone(was), i, i+1); still() {
					again = true
					continue
				}
				if b.kids = slices.Concat(was[:i], was[i].kids, was[i+1:]); still() {
					again = true
					continue
				}
				b.kids = was
				less(was[i])
			}
			for i := len(b.styles) - 1; i >= 0; i-- {
				was := b.styles
				if b.styles = slices.Delete(slices.Clone(was), i, i+1); still() {
					again = true
					continue
				}
				b.styles = was
			}
			if was := b.text; was != "" {
				if b.text = ""; still() {
					again = true
				} else {
					b.text = was
				}
			}
		}
		less(p.root)
	}
	if p.framed {
		if p.framed = false; !still() {
			p.framed = true
		}
	}

	return p
}

// String is p as a page to read: its elements numbered as its steps name them.
func (p *randomPage) String() string {
	var out strings.Builder
	n := 0
	var write func(b *randomBox, depth int)
	write = func(b *randomBox, depth int) {
		in, styles := strings.Repeat("  ", depth), strings.Join(b.styles, "; ")
		fmt.Fprintf(&out, "%s%d %s {%s} [%s] %q\n", in, n, b.kind, styles, b.changed, b.text)
		n++
		for _, k := range b.kids {
			write(k, depth+1)
		}
	}
	write(p.root, 0)
	fmt.Fprintf(&out, "steps %v, in a frame: %v", p.steps, p.framed)

	return out.String()
}

// TestRandomPagesAreKeptAsAWholePaintDrawsThem plays random pages, straight and in an iframe,
// each frame held to a whole paint. EMBER_RANDOM_PAGES="from count" plays others, a wrong one
// shrunk to what it takes.
func TestRandomPagesAreKeptAsAWholePaintDrawsThem(t *testing.T) { playRandomPages(t, newRandomPage) }

// TestRandomPagesOfReadersAreKeptAsAWholePaintDrawsThem is the same with elements that read the page under
// them, by a backdrop filter or a blend mode: in view, out of it, and coming in.
func TestRandomPagesOfReadersAreKeptAsAWholePaintDrawsThem(t *testing.T) {
	playRandomPages(t, newRandomPageOfReaders)
}

func playRandomPages(t *testing.T, made func(seed uint64) *randomPage) {
	t.Helper()
	from, count := uint64(1), uint64(60)
	asked := strings.Fields(os.Getenv("EMBER_RANDOM_PAGES"))
	if len(asked) == 2 {
		from, _ = strconv.ParseUint(asked[0], 10, 64)
		count, _ = strconv.ParseUint(asked[1], 10, 64)
	}

	for seed := from; seed < from+count; seed++ {
		p := made(seed)
		if p.wrongFrame() == "" {
			continue
		}
		p.shrunk()
		t.Errorf("page %d is not drawn as a whole paint of it: %s\n%v", seed, p.wrongFrame(), p)
	}
}
