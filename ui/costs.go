package ui

import "time"

// Costs is what a Document spent of the CPU in a frame: styling its tree,
// laying it out and painting it, the replays of a frame kept included.
// What a host made it do between two frames, such as a layout a script
// asked for, counts in the frame after.
type Costs struct {
	Style, Layout, Paint time.Duration
}

// costs is what the frame being drawn spent so far and what the last one
// drawn spent.
type costs struct {
	now, last Costs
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
	d.costs.last = d.costs.now
	d.costs.now = Costs{}
}
