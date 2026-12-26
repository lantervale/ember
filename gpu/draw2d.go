package gpu

import (
	"unsafe"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/wgpu"
	"github.com/lantervale/ember/render"
)

// geometry is where a drawing's vertices and indices lie on the GPU: a
// range of the window's buffers, or a recording's own.
type geometry struct {
	vertices, indices *wgpu.Buffer
	voff, vbytes      int
	ioff, ibytes      int
}

// keptRange is what the GPU holds of a recording: its geometry, uploaded
// at version (decision 0286).
type keptRange struct {
	geometry
	version uint64
	// cut is what is drawn of a recording past the device's limits, nil
	// when all of it is.
	cut []draw.Batch
}

// drawer draws one list's batches into a pass, and what each batch
// changes between two draws: the pipeline, the bind groups and the
// buffers bound, and the uniform slot the next batch takes, none from end.
type drawer struct {
	pass       *wgpu.Pass
	size, fb   geom.Vec2
	target     target2D
	into       *render.Texture
	time       float32
	slot, end  int
	current    *wgpu.RenderPipeline
	bound      *wgpu.BindGroup
	lightBound bool
	geometry   geometry
	// offset is where the batches drawn now are placed: a referred
	// recording's, nothing for the list's own.
	offset geom.Vec2
}

// bind has the pass read g's buffers, when it does not yet.
func (d *drawer) bind(g geometry) {
	if d.geometry == g {
		return
	}
	d.geometry = g
	d.pass.SetVertexBuffer(g.vertices, g.voff, g.vbytes)
	d.pass.SetIndexBuffer(g.indices, g.ioff, g.ibytes)
}

// ownRange is where s's list lies in the window's buffers, written there
// when writeAll has not.
func (r *webgpu2D) ownRange(s span) geometry {
	c := s.list
	vbytes, ibytes := s.part.vertexBytes(), s.part.indexBytes()
	if !s.written && vbytes > 0 && ibytes > 0 {
		r.dev.WriteBuffer(r.vertices, s.vertices, unsafe.Pointer(&c.Vertices[0]), vbytes)
		r.dev.WriteBuffer(r.indices, s.indices, unsafe.Pointer(&c.Indices[0]), ibytes)
		r.uploaded(vbytes + ibytes)
	}

	return geometry{
		vertices: r.vertices,
		voff:     s.vertices,
		vbytes:   vbytes,
		indices:  r.indices,
		ioff:     s.indices,
		ibytes:   ibytes,
	}
}

// keptRange is what the GPU holds of rec, uploaded now when it holds
// nothing of it or something older; false when rec draws nothing. What
// passes the device's limits is left out and reported.
func (r *webgpu2D) keptRange(rec *draw.Recording) (keptRange, bool) {
	vs, is, batches := rec.Data()
	if len(vs) == 0 || len(is) == 0 {
		return keptRange{}, false
	}
	k, ok := r.ranges.get(rec)
	if ok && k.version == rec.Version() {
		return k, true
	}
	drawn, err := wholeRoom().fit(len(vs), is, batches)
	k.cut = nil
	if err != nil {
		r.fail(err)
		k.cut = drawn.batches
	}
	if drawn.indices == 0 {
		return keptRange{}, false
	}
	vbytes, ibytes := drawn.vertexBytes(), drawn.indexBytes()
	k.vertices = r.grow(k.vertices, vbytes, wgpu.BufferVertex|wgpu.BufferCopyDst)
	k.indices = r.grow(k.indices, ibytes, wgpu.BufferIndex|wgpu.BufferCopyDst)
	r.dev.WriteBuffer(k.vertices, 0, unsafe.Pointer(&vs[0]), vbytes)
	r.dev.WriteBuffer(k.indices, 0, unsafe.Pointer(&is[0]), ibytes)
	r.uploaded(vbytes + ibytes)
	k.voff, k.vbytes, k.ioff, k.ibytes = 0, vbytes, 0, ibytes
	k.version = rec.Version()
	r.ranges.set(rec, k)

	return k, true
}

// release lets k's buffers go.
func (k keptRange) release() {
	if k.vertices != nil {
		k.vertices.Release()
	}
	if k.indices != nil {
		k.indices.Release()
	}
}

// uploaded counts n bytes of geometry sent to the GPU this frame.
func (r *webgpu2D) uploaded(n int) {
	if r.stats != nil {
		r.stats.Uploaded2D += n
	}
}

// refBatches is how many batches the recordings c refers to hold.
func refBatches(c *draw.List) int {
	n := 0
	for _, ref := range c.Refs {
		_, _, batches := ref.Rec.Data()
		n += len(batches)
	}

	return n
}

// drawKept draws rec from the buffers kept of it, placed by p: its
// vertices moved by the offset uniform, its batches' clips moved and cut
// before they scissor.
func (r *webgpu2D) drawKept(d *drawer, rec *draw.Recording, p draw.Placement) {
	k, ok := r.keptRange(rec)
	if !ok {
		return
	}
	_, _, batches := rec.Data()
	if k.cut != nil {
		batches = k.cut
	}
	d.bind(k.geometry)
	d.offset = p.Offset
	for i := range batches {
		placed := p.Place(batches[i])
		r.drawBatch(d, &placed)
	}
	d.offset = geom.Vec2{}
}

// drawBatch draws b with its blend's pipeline, its textures, its uniforms
// and its clip, in the next uniform slot. Into a pass, it leaves out what
// would show the pass in itself.
func (r *webgpu2D) drawBatch(d *drawer, b *draw.Batch) {
	if d.slot >= d.end {
		return
	}
	at := d.slot * uniformStride
	d.slot++
	if b.Count == 0 || (d.into != nil && (b.Image() == d.into || b.Mask == d.into)) {
		return
	}
	sx, sy := d.fb.X/max(d.size.X, 1), d.fb.Y/max(d.size.Y, 1)
	x, y, w, h := scissor(b, d.fb, sx, sy)
	if w <= 0 || h <= 0 {
		return
	}
	p, err := r.pipeline(b.Blend, d.target, r.shadingOf(b, d.target), b.Repeating)
	if err != nil {
		r.fail(err)
		return
	}
	if p != d.current {
		d.pass.SetPipeline(p)
		d.current = p
	}
	if !d.lightBound {
		d.pass.SetBindGroup(2, r.lights.current)
		d.lightBound = true
	}
	g, targets := r.group(*b)
	uniforms := batchUniforms(b, d.target, d.size, sx, d.time, targets)
	uniforms.Offset = [2]float32{d.offset.X, d.offset.Y}
	*(*drawUniforms)(unsafe.Pointer(&r.slots[at])) = uniforms
	d.pass.SetBindGroup(0, r.drawGroup, uint32(at)) //nolint:gosec // a slot's offset, within the uniform buffer
	if g != d.bound {
		d.pass.SetBindGroup(1, g)
		d.bound = g
		if r.stats != nil {
			r.stats.Binds2D++
		}
	}
	d.pass.SetScissor(x, y, w, h)
	d.pass.DrawIndexed(b.Count, b.First)
	if r.stats != nil {
		r.stats.Draws2D++
		r.stats.Vertices2D += b.Count
	}
}
