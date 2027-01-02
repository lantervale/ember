package gpu

import (
	"fmt"
	"image"
	imagedraw "image/draw"
	"math"
	"slices"
	"unsafe"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/errlog"
	"github.com/lantervale/ember/internal/redrawn"
	"github.com/lantervale/ember/internal/wgpu"
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/render"
	"github.com/lantervale/ember/world"
	xdraw "golang.org/x/image/draw"
)

// webgpu2D draws the 2D lists through WebGPU, into the texture the desktop
// runner gives each window this frame: the window's background, what
// negative layers drew, then the rest.
type webgpu2D struct {
	dev *wgpu.Device
	// shaders are the 2D shader reading the light picture alone, and
	// shaded, each without and with gradients, each without and with the
	// repeating kinds (see uiShader); those with them are made the first
	// time a batch asks (shader).
	shaders [2][2][2]*wgpu.Shader
	// ramps are the shader of a batch of gradients asking nothing else of
	// the 2D shader (rampOnly), without and with the repeating kinds.
	ramps [2]*wgpu.Shader
	// solid is the shader of a batch of plain colours asking nothing else.
	solid *wgpu.Shader
	// wholeShaderOnly keeps every batch on the whole shader: a test holds
	// the ramp shader's pixels to it.
	wholeShaderOnly bool
	drawSet         *wgpu.BindGroupLayout
	textures        *wgpu.BindGroupLayout
	pipelines       map[pipelineKey]*wgpu.RenderPipeline
	groups          map[groupKey]*wgpu.BindGroup
	samplers        [2][2]*wgpu.Sampler

	uniforms, vertices, indices *wgpu.Buffer
	drawGroup                   *wgpu.BindGroup

	// atlases and images are the fonts' atlases and the pictures on the
	// GPU, each until its font or picture is collected (decision 0100).
	atlases *kept[draw.Font, gpuTexture]
	images  *kept[render.Texture, gpuTexture]
	// masks are the masks of one channel on the GPU (coverageOf), each until its texture is collected.
	masks *kept[render.Texture, gpuTexture]
	// letters, pictures and coverages tell what those hold.
	letters, pictures, coverages *heldCache
	// goingOn is whether a pass of the window being drawn goes on in the texture of another (goesOn).
	goingOn bool
	// ranges are the recordings' vertices and indices on the GPU, each
	// until its recording is collected (decision 0286).
	ranges *kept[draw.Recording, keptRange]
	// targets are the textures passes draw into, by the texture their
	// pictures show, kept while their window draws them.
	targets map[*render.Texture]*passTarget
	// stamp is room for the stamp of the pass being drawn (passStamp), and drawings
	// counts the passes drawn, over every target.
	stamp    passStamp
	drawings uint64
	effects  map[*render.Effect]*webgpuEffect
	// scene draws the 3D view of a window that has one.
	scene *scene3D
	// timers time each window's passes while F3 or EMBER_STATS asks.
	timers map[*platform.Window]*wgpu.Timers
	// spans add up the GPU's spans of the frame read back, by name.
	spans spanTotals
	blank *wgpu.Texture
	alpha *wgpu.Texture
	// farDepth is the depth an effect without a scene reads: far, 1.
	farDepth *wgpu.Texture
	lights   lighting

	// slots are this window's uniforms, one uniformStride apart.
	slots []byte
	// stage gathers lists written together (writeAll).
	stage []byte
	stats *world.Stats
	frame uint64
	err   error
}

// uniformStride is how far apart one batch's uniforms are: WebGPU's
// minimum uniform offset alignment.
const uniformStride = 256

// drawUniforms is the Draw struct of uiWGSL.
type drawUniforms struct {
	Screen        [2]float32
	Scale, Time   float32
	HDR, Exposure float32
	Masked, Blend float32
	Targets       uint32
	// MaskInRed is 1 when the batch's mask is a coverage (coverageOf).
	MaskInRed uint32
	// Offset moves every vertex, in points: where a referred recording is
	// placed (decision 0286).
	Offset [2]float32
	// Round and Radii are the batch's rounded clip (decision 0058): its
	// rect in points as x, y, w, h, zero w for none, and its top-left,
	// top-right, bottom-right and bottom-left radii.
	Round, Radii [4]float32
	// CutU and CutV are the rows of the batch's Cut: what takes a point to
	// its mask's UV, CutU's w set when there is one (decision 0119).
	CutU, CutV [4]float32
	// BackU and BackV are the rows of what takes a point to the UV of the
	// batch's backdrop, its second image, BackU's w its Mix, 0 for none.
	BackU, BackV [4]float32
	// RoundU and RoundV are the rows of what takes a point to the space of
	// a rounded clip turned or skewed, RoundU's w how many points one of
	// its units spans, 0 for a clip in the screen's own space.
	RoundU, RoundV [4]float32
}

type gpuTexture struct {
	gpu     *wgpu.Texture
	version uint64
}

// atlasSize is the bytes of an atlas or of a mask of one channel, a byte a texel.
func atlasSize(atlas gpuTexture) int { return atlas.gpu.Width * atlas.gpu.Height }

// pictureSize is the bytes of a picture, four a texel.
func pictureSize(picture gpuTexture) int { return picture.gpu.Width * picture.gpu.Height * 4 }

// passTarget is the texture a pass draws into, in its window.
type passTarget struct {
	gpu, spare *wgpu.Texture
	win        *platform.Window
	used       bool
	// drawn is the stamp of what gpu holds, when held is set, and result
	// is which of the renderer's drawings drew it: what reads it stamps that.
	drawn  passStamp
	held   bool
	result uint64
	// from, when set, is the target whose texture this one goes on in (goesOn): gpu is that one's.
	from *passTarget
}

func (t *passTarget) release() {
	if t.from != nil {
		// what it went on in is another's, and holds more than that one drew
		for before := t.from; before != nil; before = before.from {
			before.held = false
		}
		return
	}
	t.gpu.Release()
	if t.spare != nil {
		t.spare.Release()
	}
}

// passFormat is what passes draw into.
const passFormat = wgpu.RGBA8Unorm

// pipelineKey is what a pipeline differs by: the batch's blend, and the
// format of what it draws into, its samples, whether it has a depth
// attachment (the 3D scene's, which 2D draws over without testing), and
// the shader's reading: shaded, and with gradients.
type pipelineKey struct {
	blend     draw.Blend
	format    wgpu.TextureFormat
	samples   int
	depth     bool
	shaded    bool
	gradients bool
	ramp      bool
	solid     bool
	repeating bool
}

// target2D is what a list draws into: its format, samples and depth, and
// the exposure of a 3D scene's HDR colours, 0 for plain colours.
type target2D struct {
	format   wgpu.TextureFormat
	samples  int
	depth    bool
	exposure float32
	// linear writes light, not colours: the light picture's glows.
	linear bool
}

// groupKey is the textures and samplers of a batch's bind group: the
// atlas, the mask, then the images.
type groupKey struct {
	views    [2 + draw.MaxImages]wgpu.TextureView
	samplers [2 + draw.MaxImages]*wgpu.Sampler
}

// blendOf is the blend state of mode m: the target's alpha accumulating as with Alpha, and the shader writing
// Multiply's colour mixed towards white and Screen's, Lighten's and
// Plus's premultiplied; Plus adds alpha too.
func blendOf(m draw.Blend) wgpu.Blend {
	alpha := wgpu.BlendComponent{Op: wgpu.Add, Src: wgpu.One, Dst: wgpu.OneMinusSrcAlpha}
	switch m {
	case draw.Lighten:
		return wgpu.Blend{Color: wgpu.BlendComponent{Op: wgpu.Max, Src: wgpu.One, Dst: wgpu.One}, Alpha: alpha}
	case draw.Occlude:
		maxed := wgpu.BlendComponent{Op: wgpu.Max, Src: wgpu.One, Dst: wgpu.One}
		return wgpu.Blend{Color: maxed, Alpha: maxed}
	case draw.Plus:
		sum := wgpu.BlendComponent{Op: wgpu.Add, Src: wgpu.One, Dst: wgpu.One}
		return wgpu.Blend{Color: sum, Alpha: sum}
	case draw.Add:
		return wgpu.Blend{Color: wgpu.BlendComponent{Op: wgpu.Add, Src: wgpu.SrcAlpha, Dst: wgpu.One}, Alpha: alpha}
	case draw.Multiply:
		return wgpu.Blend{
			Color: wgpu.BlendComponent{Op: wgpu.Add, Src: wgpu.Zero, Dst: wgpu.Src},
			Alpha: wgpu.BlendComponent{Op: wgpu.Add, Src: wgpu.Zero, Dst: wgpu.One},
		}
	case draw.Screen:
		return wgpu.Blend{Color: wgpu.BlendComponent{Op: wgpu.Add, Src: wgpu.One, Dst: wgpu.OneMinusSrc}, Alpha: alpha}
	case draw.Alpha:
	}
	return wgpu.Blend{
		Color: wgpu.BlendComponent{Op: wgpu.Add, Src: wgpu.SrcAlpha, Dst: wgpu.OneMinusSrcAlpha},
		Alpha: alpha,
	}
}

func (r *webgpu2D) init(d *wgpu.Device) error {
	r.dev = d
	for i, shaded := range [2]bool{false, true} {
		for j, gradients := range [2]bool{false, true} {
			sh, err := d.CreateShader("ui", uiShader(shaded, gradients, false))
			if err != nil {
				return err
			}
			r.shaders[i][j][0] = sh
		}
	}
	ramp, err := d.CreateShader("ui ramp", rampShader(false))
	if err != nil {
		return err
	}
	r.ramps[0] = ramp
	if r.drawSet, err = d.CreateBindGroupLayout(
		wgpu.LayoutEntry{
			Binding:    0,
			Visibility: wgpu.StageVertex | wgpu.StageFragment,
			Kind:       wgpu.BindUniform,
			Dynamic:    true,
		},
	); err != nil {
		return err
	}
	var entries []wgpu.LayoutEntry
	for i := range 2 + draw.MaxImages {
		entries = append(entries,
			wgpu.LayoutEntry{Binding: i, Visibility: wgpu.StageFragment, Kind: wgpu.BindTexture},
			wgpu.LayoutEntry{Binding: 10 + i, Visibility: wgpu.StageFragment, Kind: wgpu.BindSampler})
	}
	if r.textures, err = d.CreateBindGroupLayout(entries...); err != nil {
		return err
	}
	r.pipelines = map[pipelineKey]*wgpu.RenderPipeline{}
	r.groups = map[groupKey]*wgpu.BindGroup{}
	r.atlases = newKept[draw.Font, gpuTexture]()
	r.atlases.told, r.atlases.size = r.letters, atlasSize
	r.images = newKept[render.Texture, gpuTexture]()
	r.images.told, r.images.size = r.pictures, pictureSize
	r.masks = newKept[render.Texture, gpuTexture]()
	r.masks.told, r.masks.size = r.coverages, atlasSize
	r.ranges = newKept[draw.Recording, keptRange]()
	r.targets = map[*render.Texture]*passTarget{}
	for i, nearest := range [2]bool{false, true} {
		for j, repeat := range [2]bool{false, true} {
			r.samplers[i][j] = d.CreateSampler(nearest, repeat)
		}
	}
	r.blank = d.CreateTexture(1, 1, wgpu.RGBA8UnormSrgb, wgpu.UsageTextureBinding|wgpu.UsageCopyDst)
	d.WriteTexture(r.blank, []byte{255, 255, 255, 255}, 4)
	r.alpha = d.CreateTexture(1, 1, wgpu.R8Unorm, wgpu.UsageTextureBinding|wgpu.UsageCopyDst)
	d.WriteTexture(r.alpha, []byte{255}, 1)
	r.farDepth = d.CreateTexture(1, 1, wgpu.R32Float, wgpu.UsageTextureBinding|wgpu.UsageCopyDst)
	d.WriteTexture(r.farDepth, []byte{0, 0, 0x80, 0x3f}, 4)
	return r.initLights(d)
}

// shader is the 2D shader of shading s, shaded or not, knowing the
// repeating gradient kinds or not: the five without them are made at the
// start, as before them; one with them the first time a batch holding a
// repeating gradient asks, so a program drawing none pays nothing.
func (r *webgpu2D) shader(shaded bool, s uiShading, repeating bool) (*wgpu.Shader, error) {
	if s == solidShading {
		if r.solid == nil {
			solid, err := r.dev.CreateShader("ui solid", solidShader())
			if err != nil {
				return nil, err
			}
			r.solid = solid
		}

		return r.solid, nil
	}
	if s == rampShading {
		if r.ramps[boolIndex(repeating)] == nil {
			ramp, err := r.dev.CreateShader("ui ramp repeating", rampShader(true))
			if err != nil {
				return nil, err
			}
			r.ramps[1] = ramp
		}

		return r.ramps[boolIndex(repeating)], nil
	}
	gradients := s == gradientShading
	slot := &r.shaders[boolIndex(shaded)][boolIndex(gradients)][boolIndex(repeating)]
	if *slot == nil {
		sh, err := r.dev.CreateShader("ui repeating", uiShader(shaded, gradients, true))
		if err != nil {
			return nil, err
		}
		*slot = sh
	}

	return *slot, nil
}

// pipeline is the pipeline drawing in blend mode m into t with shader s,
// knowing the repeating gradient kinds or not, made the first time.
func (r *webgpu2D) pipeline(m draw.Blend, t target2D, s uiShading, repeating bool) (*wgpu.RenderPipeline, error) {
	shaded := r.lights.shading
	k := pipelineKey{m, t.format, max(t.samples, 1), t.depth, shaded, s == gradientShading, s == rampShading,
		s == solidShading, repeating}
	if p, ok := r.pipelines[k]; ok {
		return p, nil
	}
	shader, err := r.shader(shaded, s, repeating)
	if err != nil {
		return nil, err
	}
	var v draw.Vertex
	b := blendOf(m)
	p, err := r.dev.CreateRenderPipeline(wgpu.PipelineSpec{
		Label: fmt.Sprintf("ui blend %d", m), Layouts: []*wgpu.BindGroupLayout{r.drawSet, r.textures, r.lights.readSet},
		Shader: shader, Vertex: "vs", Fragment: "fs", Stride: unsafe.Sizeof(v),
		Attributes: []wgpu.Attribute{
			{Location: 0, Format: wgpu.Float32x2, Offset: unsafe.Offsetof(v.Pos)},
			{Location: 1, Format: wgpu.Float32x2, Offset: unsafe.Offsetof(v.UV)},
			{Location: 2, Format: wgpu.Float32x4, Offset: unsafe.Offsetof(v.Color)},
			{Location: 3, Format: wgpu.Float32x4, Offset: unsafe.Offsetof(v.Shape)},
			{Location: 4, Format: wgpu.Float32, Offset: unsafe.Offsetof(v.Extra)},
			{Location: 5, Format: wgpu.Float32x2, Offset: unsafe.Offsetof(v.LightUV)},
			{Location: 6, Format: wgpu.Float32x2, Offset: unsafe.Offsetof(v.LightSpread)},
		},
		Format: t.format, Blend: &b, Samples: t.samples, Depth: depthOver(t.depth),
	})
	if err != nil {
		return nil, err
	}
	r.pipelines[k] = p
	return p, nil
}

func boolIndex(b bool) int {
	if b {
		return 1
	}
	return 0
}

// depthOver is the depth state of 2D drawn over a scene's depth: never
// tested, never written.
func depthOver(depth bool) *wgpu.DepthState {
	if !depth {
		return nil
	}
	return &wgpu.DepthState{Format: sceneDepth, Always: true}
}

// sampler is how t is read: nearest or linear, clamped or repeating.
func (r *webgpu2D) sampler(t *render.Texture) *wgpu.Sampler {
	nearest := t != nil && t.Filter == render.FilterNearest
	repeat := t != nil && t.Repeat
	return r.samplers[b2i(nearest)][b2i(repeat)]
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// image is t on the GPU: the texture a pass draws into when t shows a
// pass, else t's image, uploaded again when its version changes; the
// blank texture for none.
func (r *webgpu2D) image(t *render.Texture) *wgpu.Texture {
	if p, ok := r.targets[t]; ok {
		return p.gpu
	}
	if g, ok := r.lights.glows[t]; ok {
		return g.texture
	}
	if t == nil || t.Image == nil {
		return r.blank
	}
	c, ok := r.images.get(t)
	if ok && c.version == t.Version() {
		return c.gpu
	}
	if ok && r.patch(t, c.gpu) {
		r.images.set(t, gpuTexture{gpu: c.gpu, version: t.Version()})
		return c.gpu
	}
	if ok {
		r.forgetGroups()
		c.gpu.Release()
	}
	if shapes, again := t.Image.(*redrawn.Image); again {
		var g *wgpu.Texture
		shapes.Spend(func(pixels *image.RGBA) { g = r.upload(t, pixels) })
		shapes.OnGPU(r.images.letGo(t))

		return g
	}

	return r.upload(t, t.Image)
}

// upload is a new texture on the GPU for t, with img in it, which is its image; the blank one for an empty
// one.
func (r *webgpu2D) upload(t *render.Texture, img image.Image) *wgpu.Texture {
	rgba, isRGBA := img.(*image.RGBA)
	if !isRGBA || rgba.Rect.Min != (image.Point{}) {
		b := img.Bounds()
		rgba = image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		imagedraw.Draw(rgba, rgba.Bounds(), img, b.Min, imagedraw.Src)
	}
	if rgba = uploadable(rgba); rgba == nil {
		return r.blank
	}
	format := wgpu.RGBA8UnormSrgb
	if t.Encoded {
		format = wgpu.RGBA8Unorm
	}
	g := r.dev.CreateTexture(rgba.Rect.Dx(), rgba.Rect.Dy(), format, wgpu.UsageTextureBinding|wgpu.UsageCopyDst)
	if rects, whole := t.Changes(); !whole && len(rects) > 0 && r.patch(t, g) {
		r.images.set(t, gpuTexture{gpu: g, version: t.Version()})
		return g
	}
	r.dev.WriteTexture(g, rgba.Pix, rgba.Stride)
	r.images.set(t, gpuTexture{gpu: g, version: t.Version()})
	t.Uploaded()
	return g
}

// coverageOf is the picture of t where it is an alpha alone: as a mask it needs one channel on the GPU. It
// is nil for any other texture, and for one that a device does not take as it is.
func coverageOf(t *render.Texture) *image.Alpha {
	if t == nil {
		return nil
	}
	alpha, is := t.Image.(*image.Alpha)
	if !is || alpha.Rect.Min != (image.Point{}) || alpha.Rect.Empty() {
		return nil
	}
	if max(alpha.Rect.Dx(), alpha.Rect.Dy()) > maxTextureSide {
		return nil
	}

	return alpha
}

// mask is t on the GPU for a batch to be cut by. One that is an alpha alone is held apart from the
// pictures: drawn as one of those, it is white with that alpha.
func (r *webgpu2D) mask(t *render.Texture) *wgpu.Texture {
	alpha := coverageOf(t)
	if alpha == nil {
		return r.image(t)
	}
	held, ok := r.masks.get(t)
	if ok && held.version == t.Version() {
		return held.gpu
	}
	if ok {
		r.forgetGroups()
		held.gpu.Release()
	}

	usage := wgpu.UsageTextureBinding | wgpu.UsageCopyDst
	g := r.dev.CreateTexture(alpha.Rect.Dx(), alpha.Rect.Dy(), wgpu.R8Unorm, usage)
	r.dev.WriteTexture(g, alpha.Pix, alpha.Stride)
	t.Uploaded()
	r.masks.set(t, gpuTexture{gpu: g, version: t.Version()})

	return g
}

// maxTextureSide is the longest side of a texture every WebGPU device
// takes; the device is asked for no more, and no glyph atlas grows past it.
const maxTextureSide = draw.MaxAtlasSide

// uploadable is img as a device takes it: itself when it fits, scaled down
// on each side over maxTextureSide (a draw's texture coordinates are
// fractions of the picture, so it draws at the same size, softer), nil
// when it is empty. A texture of another size fails on the device, and
// every draw of the frame with it.
func uploadable(img *image.RGBA) *image.RGBA {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	if w <= 0 || h <= 0 {
		return nil
	}
	if w <= maxTextureSide && h <= maxTextureSide {
		return img
	}
	fit := image.NewRGBA(image.Rect(0, 0, min(w, maxTextureSide), min(h, maxTextureSide)))
	xdraw.ApproxBiLinear.Scale(fit, fit.Rect, img, img.Rect, xdraw.Src, nil)
	return fit
}

// patch uploads the rectangles of t touched since its last upload into
// g, its texture on the GPU, and reports whether it could: t's image is
// an RGBA of g's size, and only rectangles changed. A texture only ever
// touched by rectangles, such as a tiled picture's page, is never
// uploaded whole: what was never painted stays clear.
func (r *webgpu2D) patch(t *render.Texture, g *wgpu.Texture) bool {
	rects, whole := t.Changes()
	rgba, isRGBA := t.Image.(*image.RGBA)
	if whole || len(rects) == 0 || !isRGBA || rgba.Rect.Min != (image.Point{}) || rgba.Rect.Dx() != g.Width ||
		rgba.Rect.Dy() != g.Height {
		return false
	}
	for _, rect := range rects {
		rect = rect.Intersect(rgba.Rect)
		if rect.Empty() {
			continue
		}
		at := rect.Min.Y*rgba.Stride + rect.Min.X*4
		end := (rect.Max.Y-1)*rgba.Stride + rect.Max.X*4
		r.dev.WriteTextureRegion(g, rect.Min.X, rect.Min.Y, rect.Dx(), rect.Dy(), rgba.Pix[at:end], rgba.Stride)
	}
	t.Uploaded()
	return true
}

// atlas is f's glyph atlas on the GPU: the rectangles of the glyphs f
// added since are uploaded into it, and it is made again, whole, when
// the atlas grew.
func (r *webgpu2D) atlas(f *draw.Font) *wgpu.Texture {
	if f == nil {
		return r.alpha
	}
	c, ok := r.atlases.get(f)
	if ok && c.version == f.Version() {
		return c.gpu
	}
	if ok && r.patchAtlas(f, c.gpu) {
		r.atlases.set(f, gpuTexture{gpu: c.gpu, version: f.Version()})
		return c.gpu
	}
	if ok {
		r.forgetGroups()
		c.gpu.Release()
	}
	a := f.Atlas
	g := r.dev.CreateTexture(a.Rect.Dx(), a.Rect.Dy(), wgpu.R8Unorm, wgpu.UsageTextureBinding|wgpu.UsageCopyDst)
	r.dev.WriteTexture(g, a.Pix, a.Stride)
	f.Uploaded()
	r.atlases.set(f, gpuTexture{gpu: g, version: f.Version()})
	return g
}

// patchAtlas uploads the rectangles of f's atlas its new glyphs fill
// into g, its texture on the GPU, and reports whether it could: the
// atlas is still the picture g was made from, only grown glyph by glyph.
func (r *webgpu2D) patchAtlas(f *draw.Font, g *wgpu.Texture) bool {
	rects, regrown := f.Changes()
	a := f.Atlas
	if regrown || len(rects) == 0 || a.Rect.Dx() != g.Width || a.Rect.Dy() != g.Height {
		return false
	}
	for _, rect := range rects {
		rect = rect.Intersect(a.Rect)
		if rect.Empty() {
			continue
		}
		at := rect.Min.Y*a.Stride + rect.Min.X
		end := (rect.Max.Y-1)*a.Stride + rect.Max.X
		r.dev.WriteTextureRegion(g, rect.Min.X, rect.Min.Y, rect.Dx(), rect.Dy(), a.Pix[at:end], a.Stride)
	}
	f.Uploaded()
	return true
}

// sweep releases the textures of the fonts and the pictures collected
// since the last frame.
func (r *webgpu2D) sweep() {
	release := func(g gpuTexture) { g.gpu.Release() }
	atlases, images, masks := r.atlases.sweep(release), r.images.sweep(release), r.masks.sweep(release)
	r.ranges.sweep(keptRange.release)
	if atlases || images || masks {
		r.forgetGroups()
	}
}

// forgetGroups lets every texture bind group go, when a texture they hold
// is replaced.
func (r *webgpu2D) forgetGroups() {
	for k, g := range r.lights.pictureGroups {
		g.Release()
		delete(r.lights.pictureGroups, k)
	}
	for k, g := range r.groups {
		g.Release()
		delete(r.groups, k)
	}
}

// group is the bind group of b's textures, made the first time, and the
// bits of its images that are passes' targets.
func (r *webgpu2D) group(b draw.Batch) (*wgpu.BindGroup, uint32) {
	var k groupKey
	k.views[0], k.samplers[0] = r.atlas(b.Atlas).View(), r.samplers[0][0]
	k.views[1], k.samplers[1] = r.blank.View(), r.samplers[0][0]
	switch {
	case b.Mask != nil:
		k.views[1], k.samplers[1] = r.mask(b.Mask).View(), r.sampler(b.Mask)
	case !b.Cut.IsZero():
		k.views[1], k.samplers[1] = r.mask(b.Cut.Mask).View(), r.sampler(b.Cut.Mask)
	}
	for i := range draw.MaxImages {
		k.views[2+i], k.samplers[2+i] = r.blank.View(), r.samplers[0][0]
		if i < b.ImageCount {
			k.views[2+i], k.samplers[2+i] = r.image(b.Images[i]).View(), r.sampler(b.Images[i])
		}
	}
	targets := uint32(0)
	for i := range b.ImageCount {
		_, pass := r.targets[b.Images[i]]
		_, glow := r.lights.glows[b.Images[i]]
		if pass || glow || b.Images[i] != nil && b.Images[i].Encoded {
			targets |= 1 << i
		}
	}
	if g, ok := r.groups[k]; ok {
		return g, targets
	}
	var entries []wgpu.BindEntry
	for i := range k.views {
		entries = append(
			entries,
			wgpu.BindEntry{Binding: i, View: k.views[i]},
			wgpu.BindEntry{Binding: 10 + i, Sampler: k.samplers[i]},
		)
	}
	g := r.dev.CreateBindGroup(r.textures, entries...)
	r.groups[k] = g
	return g, targets
}

// span is where one list's vertices, indices and batch uniforms go in this
// window's buffers.
type span struct {
	list                    *draw.List
	vertices, indices, slot int
	// slots is how many batches it may draw, its recordings' included.
	slots int
	// part is what of the list is drawn, all of it but past the device's
	// limits.
	part part
	// written is set once the list is in the buffers, written with
	// others by writeAll, so record leaves it.
	written bool
	// goesOn is set for a list whose first batch is in the texture already (goesOn).
	goesOn bool
}

// writeAll writes the lists of spans into the buffers in one write each
// for their vertices and their indices, through stage, and marks them
// written: many small lists, such as silhouettes, cost one call. A few
// are left to record, which writes each straight from its list.
func (r *webgpu2D) writeAll(spans []*span) {
	if len(spans) <= 4 {
		return
	}
	v0, v1, i0, i1 := spans[0].vertices, 0, spans[0].indices, 0
	for _, s := range spans {
		v0, i0 = min(v0, s.vertices), min(i0, s.indices)
		v1, i1 = max(v1, s.vertices+s.part.vertexBytes()), max(i1, s.indices+s.part.indexBytes())
	}
	r.stage = slices.Grow(r.stage[:0], max(v1-v0, i1-i0))[:max(v1-v0, i1-i0)]
	for _, s := range spans {
		copy(
			r.stage[s.vertices-v0:],
			unsafe.Slice((*byte)(unsafe.Pointer(&s.list.Vertices[0])), s.part.vertexBytes()),
		)
	}
	r.dev.WriteBuffer(r.vertices, v0, unsafe.Pointer(&r.stage[0]), v1-v0)
	for _, s := range spans {
		copy(r.stage[s.indices-i0:], unsafe.Slice((*byte)(unsafe.Pointer(&s.list.Indices[0])), s.part.indexBytes()))
	}
	r.dev.WriteBuffer(r.indices, i0, unsafe.Pointer(&r.stage[0]), i1-i0)
	r.uploaded(v1 - v0 + i1 - i0)
	for _, s := range spans {
		s.written = true
	}
}

// plan places lists one after another in the buffers, and grows the
// buffers to hold them all, before anything is recorded: a write lands
// before the submit that reads it, so lists of one submit never share a
// range. What passes the device's limits is left out and reported.
func (r *webgpu2D) plan(lists []*draw.List) []span {
	var spans []span
	v, i, slots := 0, 0, 0
	left := wholeRoom()
	for _, c := range lists {
		if c == nil || (len(c.Vertices) == 0 || len(c.Indices) == 0) && len(c.Refs) == 0 {
			continue
		}
		drawn, err := left.fit(len(c.Vertices), c.Indices, c.Batches)
		if err != nil {
			r.fail(err)
		}
		if drawn.indices == 0 && len(c.Refs) == 0 {
			continue
		}
		left = left.take(drawn)
		replayed, err := left.slots(refBatches(c))
		if err != nil {
			r.fail(err)
		}
		left.uniforms -= replayed * uniformStride
		taken := len(drawn.batches) + replayed
		spans = append(spans, span{list: c, vertices: v, indices: i, slot: slots, slots: taken, part: drawn})
		v += align(drawn.vertexBytes(), bufferAlign)
		i += align(drawn.indexBytes(), bufferAlign)
		slots += taken
	}
	r.vertices = r.grow(r.vertices, v, wgpu.BufferVertex|wgpu.BufferCopyDst)
	r.indices = r.grow(r.indices, i, wgpu.BufferIndex|wgpu.BufferCopyDst)
	need := max(slots, 1) * uniformStride
	if r.uniforms == nil || r.uniforms.Size < need {
		r.uniforms = r.grow(r.uniforms, need, wgpu.BufferUniform|wgpu.BufferCopyDst)
		if r.drawGroup != nil {
			r.drawGroup.Release()
		}
		r.drawGroup = r.dev.CreateBindGroup(
			r.drawSet,
			wgpu.BindEntry{Binding: 0, Buffer: r.uniforms, Size: int(unsafe.Sizeof(drawUniforms{}))},
		)
	}
	if cap(r.slots) < slots*uniformStride {
		r.slots = make([]byte, slots*uniformStride)
	}
	r.slots = r.slots[:slots*uniformStride]
	return spans
}

// grow is b, or, when b is nil or holds fewer than size bytes, a new
// buffer at least twice as big where the device allows it, so it seldom
// grows.
func (r *webgpu2D) grow(b *wgpu.Buffer, size int, usage wgpu.Usage) *wgpu.Buffer {
	size = max(size, 4096)
	if b != nil && b.Size >= size {
		return b
	}
	if b != nil {
		size = max(size, min(2*b.Size, maxBuffer))
		b.Release()
	}
	return r.dev.CreateBuffer(align(size, bufferAlign), usage)
}

// bufferAlign is what lists start and buffers end on, in bytes.
const bufferAlign = 256

func align(n, to int) int { return (n + to - 1) / to * to }

// record draws s's list into pass, in size points over fb pixels of
// format: each batch with its blend's pipeline, its textures, its
// uniforms and its clip, and each recording the list refers to from the
// buffers kept of it, in its place (decision 0286). Into a pass, it
// leaves out what would show the pass in itself.
func (r *webgpu2D) record(pass *wgpu.Pass, s span, size, fb geom.Vec2, t target2D, into *render.Texture) {
	c := s.list
	d := drawer{
		pass:   pass,
		size:   size,
		fb:     fb,
		target: t,
		into:   into,
		time:   c.Time(),
		slot:   s.slot,
		end:    s.slot + s.slots,
	}
	own := r.ownRange(s)
	ref := 0
	for n := range s.part.batches {
		if n == 0 && s.goesOn {
			// the texture holds what it draws. Its slot is passed all the same: another pass may draw this
			// list too, through an effect, by the same slots
			d.slot++
			continue
		}
		for ref < len(c.Refs) && c.Refs[ref].Batch <= n {
			r.drawKept(&d, c.Refs[ref].Rec, c.Refs[ref].Placement)
			ref++
		}
		d.bind(own)
		r.drawBatch(&d, &s.part.batches[n])
	}
	for ; ref < len(c.Refs); ref++ {
		r.drawKept(&d, c.Refs[ref].Rec, c.Refs[ref].Placement)
	}
}

// scissor is the part of the framebuffer fb that batch b draws in, its
// clip scaled by sx, sy.
func scissor(b *draw.Batch, fb geom.Vec2, sx, sy float32) (int, int, int, int) {
	if !b.Clipped {
		return 0, 0, int(fb.X), int(fb.Y)
	}
	x0, y0 := clampTo(b.Clip.X*sx, fb.X), clampTo(b.Clip.Y*sy, fb.Y)
	x1, y1 := clampTo((b.Clip.X+b.Clip.W)*sx, fb.X), clampTo((b.Clip.Y+b.Clip.H)*sy, fb.Y)
	return x0, y0, x1 - x0, y1 - y0
}

// batchUniforms are batch b's uniforms drawn into t, for a screen of size
// points scaled by sx.
func batchUniforms(b *draw.Batch, t target2D, size geom.Vec2, sx, time float32, targets uint32) drawUniforms {
	masked, mask := float32(0), b.Cut.Mask
	if b.Mask != nil {
		masked, mask = 1, b.Mask
	}
	inRed := uint32(0)
	if coverageOf(mask) != nil {
		inRed = 1
	}
	hdr, exposure := float32(0), float32(1)
	if t.exposure > 0 {
		hdr, exposure = 1, t.exposure
	}
	if t.linear {
		hdr = 2
	}
	var cutU, cutV [4]float32
	if !b.Cut.IsZero() {
		m := b.Cut.ToMask
		cutU, cutV = [4]float32{m.X.X, m.Y.X, m.Origin.X, 1}, [4]float32{m.X.Y, m.Y.Y, m.Origin.Y, 0}
		if b.Cut.Inverted {
			cutV[3] = 1
		}
	}
	var roundU, roundV [4]float32
	if r := b.Round; r.Local() {
		m := r.ToLocal
		roundU, roundV = [4]float32{m.X.X, m.Y.X, m.Origin.X, r.Scale}, [4]float32{m.X.Y, m.Y.Y, m.Origin.Y, 0}
	}
	var backU, backV [4]float32
	if b.Mix != 0 {
		m := b.ToBackdrop
		backU, backV = [4]float32{m.X.X, m.Y.X, m.Origin.X, float32(b.Mix)}, [4]float32{m.X.Y, m.Y.Y, m.Origin.Y, 0}
	}
	return drawUniforms{
		Screen:    [2]float32{max(size.X, 1), max(size.Y, 1)},
		Scale:     sx,
		Time:      time,
		HDR:       hdr,
		Exposure:  exposure,
		Masked:    masked,
		Blend:     float32(b.Blend),
		Targets:   targets,
		MaskInRed: inRed,
		Round:     [4]float32{b.Round.Rect.X, b.Round.Rect.Y, b.Round.Rect.W, b.Round.Rect.H},
		Radii:     b.Round.Radii,
		CutU:      cutU,
		CutV:      cutV,
		BackU:     backU,
		BackV:     backV,
		RoundU:    roundU,
		RoundV:    roundV,
	}
}

// clampTo is v in [0, limit], to the nearest pixel.
func clampTo(v, limit float32) int { return int(math.Round(float64(min(max(v, 0), limit)))) }

// fail reports what couldn't be made, once.
func (r *webgpu2D) fail(err error) {
	if r.err == nil {
		r.err = err
		errlog.Print("gpu: webgpu: " + err.Error())
	}
}

// count points the counts at w's stats, zeroed once a frame.
func (r *webgpu2D) count(w *world.World) {
	r.stats = w.Stats()
	if f := w.Time().Frame; f != r.frame {
		r.frame = f
		r.sweep()
		r.stats.Draws2D, r.stats.Binds2D, r.stats.Vertices2D, r.stats.Passes2D, r.stats.Uploaded2D = 0, 0, 0, 0, 0
		r.stats.PassesKept2D = 0
	}
}

func (r *webgpu2D) Present(w *world.World, _ float32) {
	if !wm.Presenting(w) {
		return
	}
	s := wgpu.SharedOf(w)
	win := wm.Target(w)
	if s == nil || win == nil {
		return
	}
	target := s.Target(win)
	if target == nil {
		return
	}
	if r.dev == nil {
		if err := r.init(s.Device); err != nil {
			panic(fmt.Errorf("gpu: the 2D renderer can't start on this GPU: %w", err))
		}
		if r.scene != nil {
			if err := r.scene.init(s.Device); err != nil {
				r.fail(err)
				r.scene = nil
			}
		}
	}
	r.count(w)
	t := r.timer(w, win)
	t.Frame(r.spans.add)
	r.spans.record(w.Stats())
	r.window(w, win, target, t, draw.PassesFor(w, win), draw.BackFor(w, win), draw.FrontFor(w, win))
	if err := wgpu.TakeError(); err != nil {
		r.fail(err)
	}
}

// window draws win's passes into their textures, then its background,
// back list and front list into target, in one submit.
func (r *webgpu2D) window(
	w *world.World,
	win *platform.Window,
	target *wgpu.Texture,
	timers *wgpu.Timers,
	passes []*draw.Pass,
	back, front *draw.List,
) {
	if li := draw.LightingFor(w, win); li != nil {
		r.bakeStatic(li.Static)
	}
	li := draw.LightingFor(w, win)
	var occluders, emissive, ambient, debug *draw.List
	if li != nil {
		occluders, emissive, ambient, debug = li.Occluders, li.Emissive, li.AmbientMap, li.Debug
	}
	others := []*draw.List{back, front, occluders, emissive, ambient, debug}
	if li != nil {
		for _, s := range li.Silhouettes {
			others = append(others, s.List)
		}
	}
	passes = r.prepare(win, passes, others)
	planned := make([]*draw.List, 0, len(passes)+len(others))
	for _, p := range passes {
		planned = append(planned, p.List)
	}
	planned = append(planned, others...)
	spans := r.plan(planned)
	at := func(c *draw.List) (span, bool) {
		for _, s := range spans {
			if s.list == c {
				return s, true
			}
		}
		return span{}, false
	}
	e := r.dev.CreateEncoder()
	spanOf := func(c *draw.List) *span {
		if s, ok := at(c); ok && c != nil {
			return &s
		}
		return nil
	}
	ls := lightSpans{occluders: spanOf(occluders), emissive: spanOf(emissive), ambient: spanOf(ambient)}
	if li != nil {
		var written []*span
		for _, s := range li.Silhouettes {
			sp := spanOf(s.List)
			ls.silhouettes = append(ls.silhouettes, sp)
			if sp != nil {
				written = append(written, sp)
			}
		}
		r.writeAll(written)
	}
	r.light(e, win, li, ls, geom.V2(float32(target.Width), float32(target.Height)), timers)
	r.drawPasses(e, passes, at, timers)
	r.drawWindow(w, e, win, target, back, front, debug, at, timers)
	if len(r.slots) > 0 {
		r.dev.WriteBuffer(r.uniforms, 0, unsafe.Pointer(&r.slots[0]), len(r.slots))
	}
	timers.Resolve(e)
	e.Submit()
	for _, g := range r.lights.debugGroups {
		g.Release()
	}
	r.lights.debugGroups = r.lights.debugGroups[:0]
	timers.Submitted()
	r.lightsSubmitted(win)
	if r.scene != nil {
		r.scene.submitted()
	}
}

// drawPasses draws each of a window's offscreen passes, then what affects
// its picture.
func (r *webgpu2D) drawPasses(
	e *wgpu.Encoder,
	passes []*draw.Pass,
	at func(*draw.List) (span, bool),
	timers *wgpu.Timers,
) {
	var anew []bool
	if r.goingOn {
		anew = r.stale(passes)
	}
	for i, p := range passes {
		held := r.targets[p.Target]
		stamped := r.stampOf(p, &r.stamp)
		kept := stamped && held.held && held.drawn.same(&r.stamp)
		if anew != nil {
			kept = !anew[i]
		}
		if kept {
			if r.stats != nil {
				r.stats.PassesKept2D++
			}
			continue
		}
		t := held.gpu
		clearTo := &wgpu.Color{}
		if held.from != nil {
			clearTo = nil
		}
		pass := e.BeginPass(t.View(), clearTo, timers.Span("pass "+p.Name))
		if s, ok := at(p.List); ok {
			s.goesOn = held.from != nil
			r.record(
				pass,
				s,
				p.Screen,
				geom.V2(float32(p.Width), float32(p.Height)),
				target2D{format: passFormat},
				p.Target,
			)
		}
		pass.End()
		r.affect(e, held, p, timers)
		r.drawings++
		held.hold(&r.stamp, stamped, r.drawings)
		if r.stats != nil {
			r.stats.Passes2D++
		}
	}
}

// drawWindow draws win onto target: the 3D view and back list, the front
// list, the lighting debug views and the debug list.
func (r *webgpu2D) drawWindow(
	w *world.World,
	e *wgpu.Encoder,
	win *platform.Window,
	target *wgpu.Texture,
	back, front, debug *draw.List,
	at func(*draw.List) (span, bool),
	timers *wgpu.Timers,
) {
	// A 3D view draws the scene, over the back list, onto target; the
	// front list then draws over it.
	behind := []*draw.List{back, front}
	clearTo := &wgpu.Color{}
	bg := win.Background().SRGB()
	*clearTo = wgpu.Color{R: float64(bg[0]), G: float64(bg[1]), B: float64(bg[2]), A: 1}
	if r.scene != nil && r.scene.active(win) {
		var backSpan *span
		if s, ok := at(back); ok {
			backSpan = &s
		}
		if r.scene.draw(w, e, win, target, backSpan, timers) {
			behind, clearTo = []*draw.List{front}, nil
		}
	}
	pass := e.BeginPass(target.View(), clearTo, timers.Span("2d window"))
	fb := geom.V2(float32(target.Width), float32(target.Height))
	for _, c := range behind {
		if s, ok := at(c); ok {
			r.record(pass, s, win.Size(), fb, target2D{format: target.Format}, nil)
		}
	}
	r.lightDebug(w, pass, win, target.Format, fb)
	if s, ok := at(debug); ok && debug != nil {
		r.record(pass, s, win.Size(), fb, target2D{format: target.Format}, nil)
	}
	pass.End()
}

// timer is win's GPU timers, timing one frame in gpuSample while F3
// shows, every frame under EMBER_STATS.
func (r *webgpu2D) timer(w *world.World, win *platform.Window) *wgpu.Timers {
	if r.timers == nil {
		r.timers = map[*platform.Window]*wgpu.Timers{}
	}
	t := r.timers[win]
	if t == nil {
		t = r.dev.NewTimers()
		r.timers[win] = t
	}
	t.On = timing(w)
	return t
}

// prepare gives each of win's passes a texture of its size, and lets go of
// the textures of passes win no longer draws; it gives the passes there
// is something to draw for.
func (r *webgpu2D) prepare(win *platform.Window, passes []*draw.Pass, others []*draw.List) []*draw.Pass {
	out := passes[:0:0]
	for _, p := range passes {
		if p.Width > 0 && p.Height > 0 {
			out = append(out, p)
		}
	}
	on := goesOn(out, others)
	r.goingOn = len(on) > 0
	for _, p := range out {
		from := r.targets[on[p.Target]]
		t := r.targets[p.Target]
		if t != nil && (t.from != from || t.gpu.Width != p.Width || t.gpu.Height != p.Height) {
			r.forgetGroups()
			t.release()
			t = nil
		}
		if t == nil && from != nil {
			t = &passTarget{gpu: from.gpu, win: win, from: from}
			r.targets[p.Target] = t
		}
		if t == nil {
			t = &passTarget{
				gpu: r.dev.CreateTexture(
					p.Width,
					p.Height,
					passFormat,
					wgpu.UsageRenderAttachment|wgpu.UsageTextureBinding|wgpu.UsageCopySrc,
				),
				win: win,
			}
			r.targets[p.Target] = t
		}
		t.used = true
	}
	for tex, t := range r.targets {
		if t.win != win {
			continue
		}
		if !t.used {
			r.forgetGroups()
			t.release()
			delete(r.targets, tex)
		}
		t.used = false
	}
	return out
}
