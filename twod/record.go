package twod

import (
	"unsafe"

	"runtime/debug"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
)

// Mark is a point in what a Canvas draws, to record from, and where its
// pictures stood there.
type Mark struct {
	m        draw.Mark
	pictures pictureState
}

// pictureState is where a Canvas's pictures stand in a frame: the kept passes
// and the effects used so far, both in taken, the pictures open and the passes ended.
type pictureState struct {
	kept, taken, open, ended int
	effects                  []used
}

// used is how many effects of a shader a frame used.
type used struct {
	shader string
	n      int
}

// Recording is what a Canvas drew from a Mark, kept to draw again: a UI
// host's last frame, replayed when nothing in it changed. Games draw their
// entities each frame and never need one.
type Recording struct {
	r draw.Recording
	// parts are the ranges KeepAround kept round its gaps, gapped set,
	// each with the pictures it drew.
	parts  []Recording
	gapped bool
	// from and to are where the canvas's pictures stood when the drawing
	// began and ended, and passes those its pictures drew, in order: a
	// replay takes them again, kept passes and effects as they were left.
	from, to pictureState
	passes   []*draw.Pass
	// taken are those kept passes and effects as the drawing left them.
	taken []takenAt
}

// Room is the memory r holds for what it recorded, in bytes, its parts'
// and its spare room included: what a frame kept costs, and what a chunk
// rebuilt again and again must not grow.
func (r *Recording) Room() int {
	room := r.r.Room()
	for i := range r.parts {
		room += r.parts[i].Room()
	}

	return room + cap(r.parts)*int(unsafe.Sizeof(Recording{}))
}

// Mark is where u's drawing is now.
func (u *Canvas) Mark() Mark {
	m := Mark{m: u.list.Mark()}
	m.pictures = u.pictureState(m.pictures.effects)
	return m
}

// pictureState is where u's pictures stand now, its effects in room.
func (u *Canvas) pictureState(room []used) pictureState {
	p := pictureState{
		kept:    u.keptUsed,
		taken:   len(u.taken),
		open:    len(u.open),
		ended:   len(u.ended),
		effects: room[:0],
	}
	for shader, e := range u.effects {
		if e.used > 0 {
			p.effects = append(p.effects, used{shader, e.used})
		}
	}
	return p
}

// samePictures reports whether u's pictures stand as at, each shader's
// effects used as many times.
func (u *Canvas) samePictures(at pictureState) bool {
	if u.keptUsed != at.kept || len(u.open) != at.open {
		return false
	}
	n := 0
	for _, e := range u.effects {
		if e.used > 0 {
			n++
		}
	}
	if n != len(at.effects) {
		return false
	}
	for _, s := range at.effects {
		if e := u.effects[s.shader]; e == nil || e.used != s.n {
			return false
		}
	}
	return true
}

// Try runs do and gives what it panicked with and the stack there, nil
// when it did not. After a panic the canvas is as it was before do, its
// clips, transform, scope and cursor included, and what do had drawn by
// then stays: for a host that draws something it does not trust to draw
// to the end, and says what became of it.
func (u *Canvas) Try(do func()) (any, []byte) {
	before, list := *u, u.list
	var (
		m        draw.Mark
		clips    int
		panicked any
		stack    []byte
	)
	if list != nil {
		m, clips = list.Mark(), list.Clips()
	}
	func() {
		defer func() {
			if panicked = recover(); panicked == nil {
				return
			}
			stack = debug.Stack()
			*u = before
			if list != nil {
				list.Resume(m, clips)
			}
		}()
		do()
	}()
	return panicked, stack
}

// Keep keeps what u drew since m in r, reusing its room, and reports
// whether Replay can draw it again: not when it was lit, masked, cut by
// a picture or a pass's picture, or when u's transform, modulate, blend or
// clip moved since m.
//
// The pictures it drew are kept too: their passes, which u keeps from
// frame to frame, are handed to the GPU again by a replay.
func (u *Canvas) Keep(m Mark, r *Recording) bool {
	now := u.Mark()
	if !draw.SameStates(m.m, now.m) {
		r.gapped = false
		r.r.Forget()
		return false
	}
	return u.keepRange(m, now, r)
}

// keepRange keeps what u drew from one mark to a later one in r, as Keep
// does, under the state at from whatever the state at to: a part of a
// drawing kept round its gaps.
func (u *Canvas) keepRange(from, to Mark, r *Recording) bool {
	r.gapped = false
	r.passes = r.passes[:0]
	if to.pictures.open != from.pictures.open || to.pictures.ended < from.pictures.ended {
		r.r.Forget()
		return false
	}
	r.passes = append(r.passes, u.ended[from.pictures.ended:to.pictures.ended]...)
	r.from = from.pictures
	r.from.effects = append(r.from.effects[:0:0], from.pictures.effects...)
	r.to = to.pictures
	r.to.effects = append(r.to.effects[:0:0], to.pictures.effects...)
	clear(r.taken)
	r.taken = append(r.taken[:0], u.taken[from.pictures.taken:to.pictures.taken]...)

	return u.list.RecordRangePictured(from.m, to.m, &r.r, r.passes)
}

// standing reports whether the pictures of r can be shown again: u's pictures stand as when r began, and
// no other drawing took r's kept passes and effects since, as another page shown in the same window does.
func (u *Canvas) standing(r *Recording) bool {
	if len(r.passes) == 0 {
		return true
	}

	for _, t := range r.taken {
		if !t.untouched() {
			return false
		}
	}

	return u.samePictures(r.from)
}

// Replay draws r again, at the same place, and reports whether it did:
// not when r holds nothing replayable, u's transform, modulate, blend or
// clip are not what they were when r was recorded, or, when it drew
// pictures, u's pictures do not stand as they did then: their kept passes
// and effects are another drawing's this frame, or were since.
func (u *Canvas) Replay(r *Recording) bool { return u.ReplayAt(r, Placing{}) }

// takePictures has u's pictures stand as r left them: its kept passes
// and effects used, its passes ended, to be handed to the GPU.
func (u *Canvas) takePictures(r *Recording) {
	if len(r.passes) == 0 {
		return
	}
	u.keptUsed = r.to.kept
	for _, s := range r.to.effects {
		u.effects[s.shader].used = s.n
	}
	u.taken = append(u.taken, r.taken...)
	u.ended = append(u.ended, r.passes...)
}

// SameDrawing paints whole, through paint, after what u drew since m,
// holds the two to each other triangle for triangle, and takes the whole
// paint back, the pictures it opened with it: the check of a replay
// against a whole paint of the same (decision 0286). It describes the
// first difference.
func (u *Canvas) SameDrawing(m Mark, paint func()) (string, bool) {
	return u.SameDrawingWithin(m, 0, paint)
}

// SameDrawingWithin is SameDrawing with the vertices held to within
// points of each other: a replay placed on a translation, rounded as a
// float is, against a whole paint at the place.
func (u *Canvas) SameDrawingWithin(m Mark, within float32, paint func()) (string, bool) {
	at := u.list.Mark()
	pictures := u.pictureState(nil)
	paint()
	what, same := u.list.SameDrawing(m.m, at, u.list.Mark(), within)

	u.list.Truncate(at)
	u.restorePictures(pictures)

	return what, same
}

// SameDrawingInside is SameDrawingWithin of what touches inside alone, in
// u's pixels: a frame drawn a screen ahead of its viewport and placed,
// against a whole paint a screen ahead of the same viewport.
func (u *Canvas) SameDrawingInside(m Mark, within float32, inside geom.Rect, paint func()) (string, bool) {
	at := u.list.Mark()
	pictures := u.pictureState(nil)
	paint()
	what, same := u.list.SameDrawingInside(m.m, at, u.list.Mark(), within, inside, u.ended)

	u.list.Truncate(at)
	u.restorePictures(pictures)

	return what, same
}

// restorePictures has u's pictures stand as at p again: its kept passes
// and effects used as many times, the passes ended since dropped.
func (u *Canvas) restorePictures(p pictureState) {
	u.keptUsed = p.kept
	for _, e := range u.effects {
		e.used = 0
	}
	for _, s := range p.effects {
		u.effects[s.shader].used = s.n
	}
	clear(u.taken[p.taken:])
	u.taken = u.taken[:p.taken]
	clear(u.ended[p.ended:])
	u.ended = u.ended[:p.ended]
}

// Placing is where a Canvas draws a recording other than where it was
// recorded (decision 0286): moved by Offset and, when Clipped, cut to
// Clip, both in the points of the window the canvas draws in. The GPU
// applies it as it draws the recording from the buffers it keeps, so a
// frame that only moves what it drew, a scroll, uploads nothing.
type Placing struct {
	Offset  geom.Vec2
	Clip    geom.Rect
	Clipped bool
}

func (p Placing) draw() draw.Placement {
	return draw.Placement{Offset: p.Offset, Clip: p.Clip, Clipped: p.Clipped}
}

// ReplayAt is Replay with r drawn under p.
func (u *Canvas) ReplayAt(r *Recording, p Placing) bool {
	if r.gapped {
		return false
	}
	if !u.standing(r) {
		return false
	}
	if !u.list.ReplayAt(&r.r, p.draw()) {
		return false
	}
	u.takePictures(r)

	return true
}

// ReplayAroundAt is ReplayAround with r's parts drawn under p, each gap
// filled where fill draws it. The first part replays as ReplayAt does;
// the later ones, recorded under whatever state the gaps left, are drawn
// as recorded, their pictures taken as the first's are.
func (u *Canvas) ReplayAroundAt(r *Recording, p Placing, fill func(gap int)) bool {
	if !r.gapped {
		return false
	}
	pictures := u.pictureState(nil)
	part := func(i int) bool {
		k := &r.parts[i]
		if i == 0 {
			return u.ReplayAt(k, p)
		}
		if !u.standing(k) || !u.list.Refer(&k.r, p.draw()) {
			return false
		}
		u.takePictures(k)
		return true
	}
	if !u.list.Around(len(r.parts), part, fill) {
		u.restorePictures(pictures)
		return false
	}
	return true
}

// Truncate takes back what u drew since m, the pictures it opened with
// it: for a drawing kept to be drawn in its place by reference.
func (u *Canvas) Truncate(m Mark) {
	u.list.Truncate(m.m)
	u.restorePictures(m.pictures)
}

// CutSince cuts what u drew since m to clip, in the window's points: a
// page painted past the viewport, to be placed by a scroll later, shows
// only its viewport now.
func (u *Canvas) CutSince(m Mark, clip geom.Rect) { u.list.CutSince(m.m, clip) }

// Glyphs reports whether r, or a part of it, draws text.
func (r *Recording) Glyphs() bool {
	if r.r.Glyphs() {
		return true
	}
	for i := range r.parts {
		if r.parts[i].Glyphs() {
			return true
		}
	}
	return false
}
