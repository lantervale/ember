package paint

import (
	"encoding/binary"
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/twod"
)

// A gradient is drawn as one quad reading a ramp: a picture whose first
// row is the gradient's colours from the start of its line to its end
// (decision 0298), blended between stops in encoded sRGB, premultiplied,
// as Chrome blends them, and filtered as stored (twod.Encoded), so the
// GPU blends two texels the same way. The ramp is rampTexelsPerPixel
// texels a device pixel of the line, the nearest to Chrome of those
// measured (decision 0298). Its second row says where a hard stop stands
// between a texel and the next, which the GPU turns at and never blends
// across, so a pixel takes the colour its centre lies on, as Chrome's.
// Ramps are shared by their stops, their placing and their width.

// rampTexelsPerPixel is how many texels a ramp holds a device pixel of
// its line, and maxRampWidth bounds its texels: a longer line reads a
// texel more than half a pixel long.
const (
	rampTexelsPerPixel = 2
	maxRampWidth       = 8192
)

// rampRows are the rows of a ramp with hard stops: its colours, then
// where they stand; a ramp without is its colours alone, read once a
// pixel.
const rampRows = 2

// placed is a stop placed on the gradient line: at from its start, its
// colour in encoded sRGB, premultiplied.
type placed struct {
	at   float32
	rgba [4]float32
}

// placedStops are g's stops on a line span long, placed as CSS places
// them: a stop before an earlier one stands with it, and the unplaced
// ones share the room between the placed ones round them.
func placedStops(g *computed.Gradient, span float32) []placed {
	n := len(g.Stops)
	at := make([]float32, n)
	set := make([]bool, n)
	most := float32(math.Inf(-1))
	for i, s := range g.Stops {
		switch {
		case s.Placed:
			at[i], set[i] = s.At.At(span), true
		case i == 0:
			at[i], set[i] = 0, true
		case i == n-1:
			at[i], set[i] = span, true
		}
		if set[i] {
			at[i] = max(at[i], most)
			most = at[i]
		}
	}
	for i := 0; i < n; i++ {
		if set[i] {
			continue
		}
		j := i
		for !set[j] {
			j++
		}
		from, to := at[i-1], at[j]
		for k := i; k < j; k++ {
			at[k] = from + (to-from)*float32(k-i+1)/float32(j-i+1)
		}
		i = j
	}
	out := make([]placed, n)
	for i, s := range g.Stops {
		out[i] = placed{at: at[i], rgba: encoded(s.Color)}
	}

	return out
}

// colourAt is the gradient's colour at u along its line: the first stop's
// before it, the last's after it, blended between two stops, the later of
// two standing together winning past them.
func colourAt(stops []placed, u float32) [4]float32 {
	if u <= stops[0].at {
		return stops[0].rgba
	}
	for i := 1; i < len(stops); i++ {
		a, b := stops[i-1], stops[i]
		if u > b.at {
			continue
		}
		if b.at <= a.at {
			return b.rgba
		}

		return mix(a.rgba, b.rgba, (u-a.at)/(b.at-a.at))
	}

	return stops[len(stops)-1].rgba
}

func mix(a, b [4]float32, t float32) [4]float32 {
	for i := range a {
		a[i] += (b[i] - a[i]) * t
	}

	return a
}

// rampWidth is the texels of a ramp for a line px device pixels long:
// rampTexelsPerPixel a pixel, two at least.
func rampWidth(px float32) int {
	return int(min(max(math.Ceil(float64(px*rampTexelsPerPixel)), 2), maxRampWidth))
}

// rampKey tells one ramp from another: its stops placed on a ramp of
// length 1, and its width.
type rampKey struct {
	stops string
	width int
}

func rampKeyOf(stops []placed, length float32, width int) rampKey {
	var b []byte
	for _, s := range stops {
		b = binary.LittleEndian.AppendUint32(b, math.Float32bits(s.at/length))
		for _, v := range s.rgba {
			b = binary.LittleEndian.AppendUint32(b, math.Float32bits(v))
		}
	}

	return rampKey{stops: string(b), width: width}
}

// rampCache keeps the ramps drawn so far, let go all at once past
// rampCap, which the GPU follows (decision 0100).
type rampCache struct {
	mu      sync.Mutex
	entries map[rampKey]*twod.Texture
	bytes   int
	// hits and misses count the ramps asked for that were held and were
	// not, drops those let go past the cap.
	hits, misses, drops uint64
}

const rampCap = 512

// ramps are the ramps every paint shares.
//
//nolint:gochecknoglobals // one ramp per gradient, whichever Document draws it
var ramps = sharedRampCache()

// sharedRampCache is a ramp cache listed in caches.Shared.
func sharedRampCache() *rampCache {
	c := &rampCache{}
	caches.Shared.Add(c)

	return c
}

// ramp is the ramp of stops, length long and width texels wide, made
// once.
func (c *rampCache) ramp(stops []placed, length float32, width int) *twod.Texture {
	key := rampKeyOf(stops, length, width)
	c.mu.Lock()
	defer c.mu.Unlock()
	if tex, ok := c.entries[key]; ok {
		c.hits++

		return tex
	}
	c.misses++

	if len(c.entries) >= rampCap {
		c.drops += uint64(len(c.entries))
		c.letGo()
	}
	if c.entries == nil {
		c.entries = map[rampKey]*twod.Texture{}
	}

	tex := drawRamp(stops, length, width)
	c.entries[key] = tex
	c.bytes += rampBytes(tex)

	return tex
}

// letGo forgets every ramp; the caller holds the lock.
func (c *rampCache) letGo() {
	c.entries = nil
	c.bytes = 0
}

// Stats is what the cache holds and did (caches.Cache): the limit is
// ramps, the bytes their pixels.
func (c *rampCache) Stats() caches.Stats {
	c.mu.Lock()
	defer c.mu.Unlock()

	return caches.Stats{
		Name:    "gradient ramps",
		Entries: len(c.entries),
		Bytes:   c.bytes,
		Limit:   rampCap,
		Hits:    c.hits,
		Misses:  c.misses,
		Drops:   c.drops,
	}
}

// Empty lets every ramp go and starts the counts over: a gradient drawn
// again makes its ramp anew, to the same colours.
func (c *rampCache) Empty() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.letGo()
	c.hits, c.misses, c.drops = 0, 0, 0
}

// rampBytes is what a ramp's picture holds: its rows of texels, four
// bytes each.
func rampBytes(tex *twod.Texture) int {
	b := tex.Image.Bounds()

	return b.Dx() * b.Dy() * 4
}

// drawRamp is the ramp's picture: texel i of its first row the colour at
// i/(width-1) of its length, the first texel its start, the last its end,
// and its second row the hard stops (markHardStops).
func drawRamp(stops []placed, length float32, width int) *twod.Texture {
	onTexels := make([]placed, len(stops))
	for i, s := range stops {
		at := s.at / length * float32(width-1)
		onTexels[i] = placed{at: at, rgba: s.rgba}
	}

	rows := 1
	hard := hardStops(onTexels, width)
	if len(hard) > 0 {
		rows = rampRows
	}
	img := image.NewRGBA(image.Rect(0, 0, width, rows))
	for i := range width {
		c := colourAt(onTexels, float32(i))
		for k, v := range c {
			img.Pix[i*4+k] = uint8(math.Round(float64(min(max(v, 0), 1)) * 255))
		}
	}
	for texel, mark := range hard {
		img.SetRGBA(texel, 1, mark)
	}

	return twod.NewTexture(img, twod.Encoded())
}

// hardStops is where the colour of stops, placed in texels on a ramp
// width wide, turns at once: by the texel before each hard stop, a mark
// for the ramp's second row, opaque, its red and green the high and the
// low byte of how far the stop is toward the next texel. Of two between
// the same texels, less than half a pixel apart, the last counts.
func hardStops(stops []placed, width int) map[int]color.RGBA {
	last := width - 1
	var marks map[int]color.RGBA
	for i := 1; i < len(stops); i++ {
		a, b := stops[i-1], stops[i]
		if b.at > a.at || a.rgba == b.rgba || b.at < 0 || b.at >= float32(last) {
			continue
		}

		texel := int(b.at)
		past := uint16(math.Round(float64(b.at-float32(texel)) * math.MaxUint16))
		if marks == nil {
			marks = map[int]color.RGBA{}
		}
		marks[texel] = color.RGBA{R: uint8(past >> 8), G: uint8(past & 0xff), A: 0xff}
	}

	return marks
}

// rampOf is g's ramp, its stops placed on a line of line, the ramp
// length long from the line's start (past the line for a radial
// gradient, to the farthest corner) and rampTexelsPerPixel texels a
// device pixel of px, and its width.
func (p *painter) rampOf(g *computed.Gradient, line, length, px float32) (*twod.Texture, float32) {
	stops := placedStops(g, line)
	width := fittingWidth(stops, length, rampWidth(px*max(p.scale, 1)))
	tex := ramps.ramp(stops, length, width)

	return tex, float32(width)
}

// fittingWidth is the width a ramp of stops, on a line length long, needs
// to draw what the fine ramp of two texels a pixel draws: the GPU blends
// two texels linearly, as the ramp blends two stops, so a ramp whose
// texels' centres fall on every stop, within half a fine texel, is exact,
// and two texels draw a gradient of two stops at its ends whatever its
// length. A hard stop needs the fine ramp: its second row places it
// between two texels a pixel.
func fittingWidth(stops []placed, length float32, fine int) int {
	at := make([]float64, 0, len(stops))
	for i, s := range stops {
		if i > 0 && s.at <= stops[i-1].at && s.rgba != stops[i-1].rgba {
			return fine
		}
		at = append(at, float64(min(max(s.at/length, 0), 1)))
	}
	for width := 2; width < fine; width++ {
		texels := float64(width - 1)
		tolerance := 0.5 * texels / float64(fine-1)
		fits := true
		for _, p := range at {
			x := p * texels
			if math.Abs(x-math.Round(x)) > tolerance {
				fits = false
				break
			}
		}
		if fits {
			return width
		}
	}

	return fine
}

// cornerReach is how far the farthest corner of area lies from c, in
// units of the radii rx across and ry down.
func cornerReach(area geom.Rect, c geom.Vec2, rx, ry float32) float32 {
	reach := float32(0)
	for _, q := range cornersOf(area) {
		d := q.Sub(c)
		reach = max(reach, float32(math.Hypot(float64(d.X/rx), float64(d.Y/ry))))
	}

	return max(reach, 1e-3)
}
