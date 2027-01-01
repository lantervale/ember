package twod

import (
	"cmp"
	"slices"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/render"
)

// Picture is what a Canvas drew between BeginPicture and EndPicture, kept
// apart to be shown as one image through effects (DrawPicture): a group
// blurred, recoloured or shadowed as a whole. It holds for the frame it
// was drawn in.
type Picture struct {
	pass  *draw.Pass
	outer *draw.List
	rect  geom.Rect
	shown int
}

// Rect is where the picture lies, in the points of the surface it was
// drawn on: what was drawn in it, the margin around, on whole pixels.
func (p *Picture) Rect() geom.Rect { return p.rect }

// kept is a pass a Canvas keeps from frame to frame for its pictures, so
// the GPU keeps its texture, with the list it draws when it is a
// picture's own and the picture.
type kept struct {
	taking

	pass *draw.Pass
	list *draw.List
	pic  Picture
}

// taking counts the drawings that took a kept pass or effect, each drawing over the one before.
type taking struct{ times uint64 }

// take has the drawing going on take t, over what the last one that did left there.
func (u *Canvas) take(t *taking) {
	t.times++
	u.taken = append(u.taken, takenAt{of: t, times: t.times})
}

// takenAt is one of them as a drawing left it.
type takenAt struct {
	of    *taking
	times uint64
}

// untouched reports whether no other drawing took it since.
func (t takenAt) untouched() bool { return t.of.times == t.times }

// keep is the next pass kept for this frame's pictures.
func (u *Canvas) keep() *kept {
	// A drawing replayed takes the place of kept passes that may be let go of since (dropSpares).
	for u.keptUsed >= len(u.kept) {
		pass := draw.NewPass()
		pass.Passing = true
		u.kept = append(u.kept, &kept{pass: pass, list: &draw.List{}})
	}
	k := u.kept[u.keptUsed]
	u.take(&k.taking)
	u.keptUsed++
	return k
}

// dropSpares lets go of the kept passes that this frame did not use. What they drew last would hold
// the letters and pictures of a page long gone, and the GPU keeps no texture for them either.
func (u *Canvas) dropSpares() {
	used := min(u.keptUsed, len(u.kept))
	clear(u.kept[used:])
	u.kept = u.kept[:used]
}

// closeLast ends the picture begun last, and leaves nothing of it past the end of those open.
func (u *Canvas) closeLast() {
	last := len(u.open) - 1
	u.open[last] = nil
	u.open = u.open[:last]
}

// surface is the size, in points and pixels, of what the canvas draws on
// now: the picture it draws in, the window, or the pass of a camera's
// Resolution or render texture.
func (u *Canvas) surface() (geom.Vec2, geom.Vec2) {
	if n := len(u.open); n > 0 {
		p := u.open[n-1].pass
		return p.Screen, geom.V2(float32(p.Width), float32(p.Height))
	}
	if u.pass != nil {
		return u.pass.Screen, geom.V2(float32(u.pass.Width), float32(u.pass.Height))
	}
	s := u.Screen()
	screen, fb := geom.V2(s.W, s.H), u.framebuffer()
	if fb.X <= 0 || fb.Y <= 0 {
		fb = screen
	}
	return screen, fb
}

// BeginPicture draws what is drawn next into a picture of its own, over a
// transparent surface as large as the canvas's, until EndPicture. The
// transform and modulate carry into it; the clips do not, as the picture
// is shown under those in place when it is drawn.
func (u *Canvas) BeginPicture() { u.BeginScaledPicture(1) }

// BeginScaledPicture begins a picture as BeginPicture does, drawn at f
// times the pixels of the surface, from 0 to 1, and shown stretched smooth
// over the same points: a page drawn at a fraction of the cost. The
// pictures begun in it are drawn at that fraction too. f of 1 or more, or
// of 0 or less, is BeginPicture.
func (u *Canvas) BeginScaledPicture(f float32) {
	if f <= 0 || f > 1 {
		f = 1
	}
	k := u.keep()
	screen, fb := u.surface()
	fb = fb.Scale(f)
	p := k.pass
	p.List = k.list
	p.Width, p.Height, p.Screen = max(int(fb.X+0.5), 1), max(int(fb.Y+0.5), 1), screen
	p.Effects = p.Effects[:0]
	p.Target.Filter = Linear
	p.Name = cmp.Or(u.pictureName, "picture")
	p.List.Reset(u.list.Time())
	p.List.SnapVertices = u.list.SnapVertices
	p.List.SetTransform(u.list.Transform())
	p.List.SetModulate(u.list.Modulate())
	p.List.RestoreLight(u.list.Light())
	k.pic = Picture{pass: p, outer: u.list}
	u.open = append(u.open, &k.pic)
	u.list = p.List
}

// NamePictures names the pictures begun from now on, until it is called
// again, and gives the name there was before, to put back: the name of
// their passes, under which the GPU's time for each is recorded (as
// "gpu pass <name>"). "" names them "picture", as at first.
func (u *Canvas) NamePictures(name string) string {
	before := u.pictureName
	u.pictureName = name
	return before
}

// EndPicture ends the picture the last BeginPicture began, cut to what was
// drawn in it and margin points around, where effects may reach, and
// draws where the canvas drew before it. One in which nothing was drawn, or
// all of it off its surface, shows nothing.
func (u *Canvas) EndPicture(margin float32) *Picture {
	if len(u.open) == 0 {
		return nil
	}
	pic := u.open[len(u.open)-1]
	u.closeLast()
	u.list = pic.outer
	if !shows(pic.pass, margin) {
		return pic
	}
	if r, ok := cropRect(pic.pass, margin); ok {
		if whole := (geom.Rect{W: pic.pass.Screen.X, H: pic.pass.Screen.Y}); nearlyAll(r, whole) {
			r = whole
		}
		crop(pic.pass, r)
		pic.rect = r
	}
	u.ended = append(u.ended, pic.pass)
	return pic
}

// CropPicture is a picture of the part of pic in r, in the points of the
// surface pic was drawn on, on whole pixels with transparent ones around,
// so that effects shown through it run over that part, not over the
// whole of pic: a backdrop filter blurs what is under its box, not the
// window. Shown, it lies where the part did in pic. nil when r misses pic,
// pic itself when r holds more than worthCutting of it: copying most of
// a picture costs more than effects over the rest spare.
func (u *Canvas) CropPicture(pic *Picture, r geom.Rect) *Picture {
	if pic == nil || pic.rect.W <= 0 || pic.rect.H <= 0 {
		return nil
	}
	x0, x1 := max(r.X, pic.rect.X), min(r.X+r.W, pic.rect.X+pic.rect.W)
	y0, y1 := max(r.Y, pic.rect.Y), min(r.Y+r.H, pic.rect.Y+pic.rect.H)
	if x1 <= x0 || y1 <= y0 {
		return nil
	}
	if (x1-x0)*(y1-y0) > pic.rect.W*pic.rect.H*worthCutting {
		return pic
	}
	u.BeginPicture()
	u.DrawPicture(pic)
	cut := u.open[len(u.open)-1]
	u.closeLast()
	u.list = cut.outer
	pass := cut.pass
	kx, ky := float32(pass.Width)/pass.Screen.X, float32(pass.Height)/pass.Screen.Y
	a, b := span(x0*kx, x1*kx, pass.Width)
	c, d := span(y0*ky, y1*ky, pass.Height)
	cut.rect = geom.Rect{X: float32(a) / kx, Y: float32(c) / ky, W: float32(b-a) / kx, H: float32(d-c) / ky}
	crop(pass, cut.rect)
	u.ended = append(u.ended, pass)
	return cut
}

// worthCutting is the share of a picture past which CropPicture keeps it
// whole.
const worthCutting = 0.5

// showing is the pass that shows pic through effects: its own the first
// time, and again while neither time has any effect; else another drawing
// its list. Through effects, it is named as
// the pictures are now (NamePictures): what asked for the effects pays
// for them, as a backdrop filter for the picture under it.
func (u *Canvas) showing(pic *Picture, effects []*render.Effect) *draw.Pass {
	p := pic.pass
	if pic.shown > 0 && len(effects) == 0 && len(p.Effects) == 0 {
		pic.shown++
		return p
	}
	if pic.shown > 0 {
		k := u.keep()
		k.pass.List, k.pass.Width, k.pass.Height, k.pass.Screen = p.List, p.Width, p.Height, p.Screen
		k.pass.Target.Filter, k.pass.Name = Linear, p.Name
		i := slices.Index(u.ended, p)
		u.ended = slices.Insert(u.ended, max(i, 0), k.pass)
		p = k.pass
	}
	pic.shown++
	p.Effects = append(p.Effects[:0], effects...)
	if len(effects) > 0 && u.pictureName != "" {
		p.Name = u.pictureName
	}
	return p
}

// DrawPicture shows pic, through effects in order, over what is drawn,
// in the clip in place. Drawn again, it shows again over itself, through
// other effects: a shadow first, then the picture over it.
func (u *Canvas) DrawPicture(pic *Picture, effects ...*render.Effect) {
	u.showPicture(pic, draw.Alpha, effects)
}

// SumPicture shows pic as DrawPicture does, its colours and alpha added
// to what is drawn: two pictures cut apart join without a seam.
func (u *Canvas) SumPicture(pic *Picture, effects ...*render.Effect) {
	u.showPicture(pic, draw.Plus, effects)
}

// PushClipPicture cuts what is drawn next to pic's alpha where it lies,
// nothing showing outside it, until PopClip; Inverted cuts it where pic
// is opaque, all showing outside it. Only the innermost picture or mask
// cuts, as PushClipMask says. pic must be drawn in the frame.
func (u *Canvas) PushClipPicture(pic *Picture, opts ...MaskOption) {
	var m maskSpec
	for _, o := range opts {
		o.mask(&m)
	}
	xf := u.list.Transform()
	u.list.SetTransform(geom.Identity2D())
	defer u.list.SetTransform(xf)
	if pic == nil {
		pic = &Picture{}
	}
	var mask *render.Texture
	if pic.pass != nil {
		mask = pic.pass.Target
	}
	if m.inverted {
		u.list.PushClipMaskInverted(pic.rect, mask)
		return
	}
	u.list.PushClipMask(pic.rect, mask)
}

func (u *Canvas) showPicture(pic *Picture, blend draw.Blend, effects []*render.Effect) {
	if pic == nil || pic.rect.W <= 0 || pic.rect.H <= 0 {
		return
	}
	p := u.showing(pic, effects)
	xf, mod := u.list.Transform(), u.list.Modulate()
	u.list.Picture(pic.rect, p, blend, nil)
	u.list.SetTransform(xf)
	u.list.SetModulate(mod)
}

// DrawPictureOver shows pic as DrawPicture does, its colours first mixed
// by m with those of backdrop, a picture drawn on the same surface and
// already shown under it, as CSS's mix-blend-mode mixes an element with
// its backdrop: where backdrop is clear, pic shows as it is.
func (u *Canvas) DrawPictureOver(pic, backdrop *Picture, m Mix, effects ...*render.Effect) {
	if backdrop == nil || backdrop.rect.W <= 0 || backdrop.rect.H <= 0 || m == MixNormal {
		u.DrawPicture(pic, effects...)
		return
	}
	if pic == nil || pic.rect.W <= 0 || pic.rect.H <= 0 {
		return
	}
	p := u.showing(pic, effects)
	xf, mod := u.list.Transform(), u.list.Modulate()
	u.list.PictureOver(pic.rect, p, backdrop.pass, backdrop.rect, draw.Mix(m))
	u.list.SetTransform(xf)
	u.list.SetModulate(mod)
}

// Mix is how a picture's colours mix with those under it, as CSS's
// blend modes: separable ones channel by channel, Hue to Luminosity on
// the colour's hue, saturation and luminosity.
type Mix uint8

const (
	MixNormal Mix = iota
	MixMultiply
	MixScreen
	MixOverlay
	MixDarken
	MixLighten
	MixColorDodge
	MixColorBurn
	MixHardLight
	MixSoftLight
	MixDifference
	MixExclusion
	MixHue
	MixSaturation
	MixColor
	MixLuminosity
	// MixPlusLighter adds the picture to what is under it, premultiplied,
	// up to white and opaque.
	MixPlusLighter
)

// Effect is an effect running shader that the canvas keeps from frame to
// frame: the n-th asked for with a shader in a frame is the n-th of the
// frame before, so its shader stays compiled. Set its uniforms each time.
func (u *Canvas) Effect(shader string) *render.Effect {
	if u.effects == nil {
		u.effects = map[string]*effects{}
	}
	e := u.effects[shader]
	if e == nil {
		e = &effects{}
		u.effects[shader] = e
	}
	if e.used == len(e.all) {
		e.all = append(e.all, &keptEffect{effect: render.NewEffect(shader)})
	}
	next := e.all[e.used]
	u.take(&next.taking)
	e.used++

	return next.effect
}

// keptEffect is an effect a canvas keeps from frame to frame.
type keptEffect struct {
	taking

	effect *render.Effect
}

// effects are the effects a canvas keeps for one shader, used of them
// this frame.
type effects struct {
	all  []*keptEffect
	used int
}

// placePictures puts the passes of the pictures ended since the last
// call before the passes from first on: each after those it shows, the
// pictures nested in it and those it shows as a backdrop.
func (u *Canvas) placePictures(first int) {
	if len(u.ended) == 0 {
		return
	}
	u.passes = slices.Insert(u.passes, first, u.ended...)
	clear(u.ended)
	u.ended = u.ended[:0]
}

// resetPictures forgets the pictures and effects of the frame before.
func (u *Canvas) resetPictures() {
	u.keptUsed = 0
	clear(u.taken)
	u.taken = u.taken[:0]
	clear(u.open)
	u.open = u.open[:0]
	clear(u.ended)
	u.ended = u.ended[:0]
	for _, e := range u.effects {
		e.used = 0
	}
}
