package draw //nolint:testpackage // white-box: reaches draw's unexported state

import (
	"image"
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/render"
)

// bounds is the UV box a vertex's sampling is held in: lo and hi.
func bounds(v Vertex) (geom.Vec2, geom.Vec2) {
	lo := geom.V2(v.Shape.Y, v.Shape.Z)
	hi := geom.V2(v.Shape.W, v.Extra)

	return lo, hi
}

func sameUV(a, b geom.Vec2) bool {
	d := a.Sub(b)

	return d.X*d.X+d.Y*d.Y < 1e-10
}

func TestARegionImageSamplesHalfATexelInsideItsRegion(t *testing.T) {
	tex := &render.Texture{Image: image.NewRGBA(image.Rect(0, 0, 8, 16))}
	var c List

	c.RegionImage(geom.Rect{W: 8, H: 8}, tex, geom.Rect{Y: 0.5, W: 1, H: 0.5}, color.White)

	if len(c.Vertices) != 4 {
		t.Fatalf("one quad: %d vertices", len(c.Vertices))
	}

	for _, v := range c.Vertices {
		if Kind(v.Shape.X) != KindRegionImage {
			t.Fatalf("kind %d, want KindRegionImage", Kind(v.Shape.X))
		}

		lo, hi := bounds(v)
		if !sameUV(lo, geom.V2(0.5/8, 0.5+0.5/16)) || !sameUV(hi, geom.V2(1-0.5/8, 1-0.5/16)) {
			t.Fatalf("held in %v–%v, want half a texel inside the second tile", lo, hi)
		}
	}
}

func TestAFlippedRegionImageKeepsItsBounds(t *testing.T) {
	tex := &render.Texture{Image: image.NewRGBA(image.Rect(0, 0, 8, 16))}
	var c List
	uv := [4]geom.Vec2{
		{X: 1, Y: 0.5},
		{X: 0, Y: 0.5},
		{X: 0, Y: 1},
		{X: 1, Y: 1},
	}

	c.RegionImageCorners(geom.Rect{W: 8, H: 8}, tex, uv, color.White)

	lo, hi := bounds(c.Vertices[0])
	if !sameUV(lo, geom.V2(0.5/8, 0.5+0.5/16)) || !sameUV(hi, geom.V2(1-0.5/8, 1-0.5/16)) {
		t.Fatalf("held in %v–%v, want the region whichever way it is flipped", lo, hi)
	}

	if c.Vertices[0].UV != uv[0] || c.Vertices[2].UV != uv[2] {
		t.Fatalf("its corners keep their texture points: %+v", c.Vertices)
	}
}

func TestARegionNarrowerThanATexelIsHeldAtItsMiddle(t *testing.T) {
	tex := &render.Texture{Image: image.NewRGBA(image.Rect(0, 0, 8, 8))}
	var c List

	c.RegionImage(geom.Rect{W: 8, H: 8}, tex, geom.Rect{X: 0.5, Y: 0.25, W: 0.0625, H: 0.5}, color.White)

	lo, hi := bounds(c.Vertices[0])
	if lo.X != hi.X || !sameUV(geom.V2(lo.X, 0), geom.V2(0.53125, 0)) {
		t.Fatalf("held in %v–%v, want x at the half texel's middle", lo, hi)
	}
}

func TestARepeatingRegionImageIsAPlainImage(t *testing.T) {
	tex := &render.Texture{Image: image.NewRGBA(image.Rect(0, 0, 8, 8)), Repeat: true}
	var plain, region List
	r := geom.Rect{W: 32, H: 32}
	uv := geom.Rect{W: 4, H: 4}

	plain.Image(r, tex, uv, color.White)
	region.RegionImage(r, tex, uv, color.White)

	if Kind(region.Vertices[0].Shape.X) != KindImage {
		t.Fatalf("a repeating picture wraps, so nothing holds it: kind %d", Kind(region.Vertices[0].Shape.X))
	}

	for i := range plain.Vertices {
		if plain.Vertices[i] != region.Vertices[i] {
			t.Fatalf("vertex %d: %+v, want %+v", i, region.Vertices[i], plain.Vertices[i])
		}
	}
}

func TestARegionImageBatchesAsAnImage(t *testing.T) {
	tex := &render.Texture{Image: image.NewRGBA(image.Rect(0, 0, 8, 16))}
	var c List

	c.Image(geom.Rect{W: 8, H: 8}, tex, geom.Rect{W: 1, H: 0.5}, color.White)
	c.RegionImage(geom.Rect{X: 8, W: 8, H: 8}, tex, geom.Rect{Y: 0.5, W: 1, H: 0.5}, color.White)

	if len(c.Batches) != 1 || c.Batches[0].Image() != tex || c.Batches[0].Count != 12 {
		t.Fatalf("one batch for both: %+v", c.Batches)
	}
}
