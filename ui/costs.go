package ui

import (
	"strings"
	"time"

	"github.com/lantervale/ember/clock"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/twod"
)

// Costs is what a Document spent of the CPU in a frame: styling its tree,
// laying it out and painting it, the replays of a frame kept included.
// What a host made it do between two frames, such as a layout a script
// asked for, counts in the frame after.
type Costs struct {
	Style, Layout, Paint time.Duration
	// Restyled is how many elements the frame worked the style of out,
	// LaidOut how many it gave a box anew and Pictures how many
	// pictures arrived and were made textures in it.
	Restyled, LaidOut, Pictures int
	// WholeRestyles say why each restyle of the frame that covered the
	// whole page ran, in order, each a css.Whole… constant: nil for none.
	// A page restyled whole is the costliest kind of frame, and the
	// cause names what to spare.
	WholeRestyles []string
	// Decode is the time the frame decoded pictures itself: those a
	// data: address or the Document's own files hold. A fetched picture
	// is decoded beside the frames, as it arrives.
	Decode time.Duration
	// Runs are each run of the frame's work, in the order they began,
	// each under the one it ran within: a style worked out for a layout
	// lies within the layout's run. A profiler lays them out on the
	// frame's time. They hold until the next frame is drawn: copy them to
	// keep them.
	Runs []Run
}

// Run is one run of a frame's work: Kind is style, layout, paint or
// decode, Name what it worked on when it says (a decoded picture's
// address), ID its number in the frame, from 1, and Parent the ID of the
// run it ran within, 0 for none. Began is a time of the clock package's:
// place it among times read from there.
type Run struct {
	ID, Parent int
	Kind, Name string
	Began      time.Time
	Took       time.Duration
}

// costs is what the frame being drawn spent so far and what the last one
// drawn spent.
type costs struct {
	now, last Costs
	// restyled is how many elements the style had been worked out of
	// when the frame began, and open the IDs of the runs begun and not
	// ended, the innermost last. profiled is Profile's.
	restyled int
	open     []int
	profiled bool
}

// Costs is what the last frame d drew cost, for a profiler: zero before
// its first.
func (d *Document) Costs() Costs { return d.costs.last }

// begin opens a run of kind on name in the frame's costs, within the
// innermost one open, and gives its ID for end.
func (d *Document) begin(kind, name string) int {
	c := &d.costs
	id := len(c.now.Runs) + 1
	parent := 0
	if len(c.open) > 0 {
		parent = c.open[len(c.open)-1]
	}
	c.now.Runs = append(c.now.Runs, Run{ID: id, Parent: parent, Kind: kind, Name: name, Began: clock.Now()})
	c.open = append(c.open, id)
	return id
}

// end closes the run id, and gives how long it ran.
func (d *Document) end(id int) time.Duration {
	c := &d.costs
	s := &c.now.Runs[id-1]
	s.Took = clock.Since(s.Began)
	c.open = c.open[:len(c.open)-1]
	return s.Took
}

// styled adds the run id to the frame's styling.
func (d *Document) styled(id int) {
	d.costs.now.Style += d.end(id)
}

// laidOut adds the run id to the frame's layout, less what styling took
// of it, styledBefore being what styling had spent when it began.
func (d *Document) laidOut(id int, styledBefore time.Duration) {
	took := d.end(id)
	styling := d.costs.now.Style - styledBefore
	d.costs.now.Layout += took - styling
}

// frameDrawn adds the run id to the frame's painting, and ends the
// frame: its costs become the last ones, and the next frame's runs reuse
// the room of the frame before.
func (d *Document) frameDrawn(id int) {
	d.costs.now.Paint += d.end(id)
	restyled := d.trans.Restyled()
	d.costs.now.Restyled = restyled - d.costs.restyled
	d.costs.restyled = restyled
	d.costs.now.WholeRestyles = d.trans.WholeRestyles()
	room := d.costs.last.Runs[:0]
	d.costs.last = d.costs.now
	d.costs.now = Costs{Runs: room}
}

// decodedNow is the texture of the picture file b that url names,
// decoded on the frame, its time and the picture counted in its costs.
func (d *Document) decodedNow(url string, b []byte) *twod.Texture {
	id := d.begin("decode", url)
	tex := d.decoded(url, b)
	d.costs.now.Decode += d.end(id)
	if tex != nil {
		d.costs.now.Pictures++
	}
	return tex
}

// profiledDepth is how deep under the html element a profiled frame times
// the layout of each element: body's children and theirs.
const profiledDepth = 3

// Profile has each frame from now on time, among its runs, the layout of
// each element down to profiledDepth and the paint of each stacking
// context, named after the element: a profiler's detail, at a little cost
// per element, until Profile(false).
func (d *Document) Profile(on bool) { d.costs.profiled = on }

// layoutRun opens a layout run for e, when the frame is profiled and e
// lies shallow enough, and gives what closes it.
func (d *Document) layoutRun(e *dom.Node) func() {
	if !d.costs.profiled || depthOf(e) > profiledDepth {
		return nil
	}
	id := d.begin("layout", selectorOf(e))
	return func() { d.end(id) }
}

// paintRun opens a paint run for the stacking context of e, when the
// frame is profiled, and gives what closes it.
func (d *Document) paintRun(e *dom.Node) func() {
	if !d.costs.profiled {
		return nil
	}
	id := d.begin("paint", selectorOf(e))
	return func() { d.end(id) }
}

// depthOf is how many elements lie above e.
func depthOf(e *dom.Node) int {
	depth := 0
	for p := dom.ParentOf(e); p != nil; p = dom.ParentOf(p) {
		depth++
	}
	return depth
}

// selectorOf names e as a selector would: its tag, then its id, or its
// classes when it has none.
func selectorOf(e *dom.Node) string {
	name := dom.TagOf(e).String()
	if id := e.ID(); id != "" {
		return name + "#" + id
	}
	classes := dom.ClassNames(e)
	if len(classes) == 0 {
		return name
	}
	return name + "." + strings.Join(classes, ".")
}
