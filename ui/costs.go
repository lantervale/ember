package ui

import (
	"time"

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
	// Decode is the time the frame decoded pictures itself: those a
	// data: address or the Document's own files hold. A fetched picture
	// is decoded beside the frames, as it arrives.
	Decode time.Duration
}

// costs is what the frame being drawn spent so far and what the last one
// drawn spent.
type costs struct {
	now, last Costs
	// restyled is how many elements the style had been worked out of
	// when the frame began.
	restyled int
}

// Costs is what the last frame d drew cost, for a profiler: zero before
// its first.
func (d *Document) Costs() Costs { return d.costs.last }

// styled adds the time since began to the frame's styling.
func (d *Document) styled(began time.Time) {
	d.costs.now.Style += time.Since(began)
}

// laidOut adds the time since began to the frame's layout, less what
// styling took of it, styledBefore being what styling had spent then.
func (d *Document) laidOut(began time.Time, styledBefore time.Duration) {
	styling := d.costs.now.Style - styledBefore
	d.costs.now.Layout += time.Since(began) - styling
}

// frameDrawn adds the time since began to the frame's painting, and ends
// the frame: its costs become the last ones.
func (d *Document) frameDrawn(began time.Time) {
	d.costs.now.Paint += time.Since(began)
	restyled := d.trans.Restyled()
	d.costs.now.Restyled = restyled - d.costs.restyled
	d.costs.restyled = restyled
	d.costs.last = d.costs.now
	d.costs.now = Costs{}
}

// decodedNow is the texture of the picture file b that url names,
// decoded on the frame, its time and the picture counted in its costs.
func (d *Document) decodedNow(url string, b []byte) *twod.Texture {
	began := time.Now()
	tex := d.decoded(url, b)
	d.costs.now.Decode += time.Since(began)
	if tex != nil {
		d.costs.now.Pictures++
	}
	return tex
}
