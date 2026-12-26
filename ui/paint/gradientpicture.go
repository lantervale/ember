package paint

import (
	"fmt"
	"image"
	"math"
	"sync"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/twod"
)

// A gradient as a border image has no picture of its own to cut in nine:
// it is drawn into one the size of the border image area, in device
// pixels, as CSS sizes an image without a size of its own, then cut as
// any picture. Its pixels are what the GPU reads of the ramp, done here
// once a size: the colour at each pixel's centre along the line, encoded
// and premultiplied as the ramp holds it, kept by gradient and size.

// picturePixelsCap is the most pixels a gradient picture holds: a box
// larger than that at the screen's density is drawn at fewer pixels a
// point, stretched over the box; a gradient loses nothing to it.
const picturePixelsCap = 1 << 20

// gradientPicture is g drawn over size points at scale device pixels a
// point, or fewer where that passes picturePixelsCap: the picture and
// how many of its pixels make a point.
func gradientPicture(g *computed.Gradient, size geom.Vec2, scale float32) (*twod.Texture, float32) {
	w, h := pixels(size, scale)
	for w*h > picturePixelsCap {
		scale *= float32(math.Sqrt(picturePixelsCap / float64(w*h)))
		w, h = pixels(size, scale)
	}

	return gradientPictures.picture(g, size, scale, w, h), scale
}

// lineOf is g's line over area: the stops placed on it, the length one
// period of a repeating gradient or the whole line, and where a point
// of area stands along it in the stops' units.
func lineOf(g *computed.Gradient, area geom.Rect) ([]placed, float32, func(p geom.Vec2) float32) {
	var stops []placed
	var along func(p geom.Vec2) float32
	switch g.Kind {
	case computed.ConicGradient:
		c := centreOf(g, area)
		from := float64(g.Angle) * math.Pi / 180
		stops = placedStops(g, 1)
		along = func(p geom.Vec2) float32 {
			d := p.Sub(c)
			turn := (math.Atan2(float64(d.X), float64(-d.Y)) - from) / (2 * math.Pi)

			return float32(turn - math.Floor(turn))
		}
	case computed.RadialGradient:
		c := centreOf(g, area)
		rx, ry := radialRadii(g, area, c)
		stops = placedStops(g, rx)
		along = func(p geom.Vec2) float32 {
			d := p.Sub(c)

			return float32(math.Hypot(float64(d.X/rx), float64(d.Y/ry))) * rx
		}
	case computed.LinearGradient:
		d := lineDirection(g, area)
		span := float32(math.Abs(float64(area.W*d.X)) + math.Abs(float64(area.H*d.Y)))
		start := geom.V2(area.X+area.W/2, area.Y+area.H/2).Sub(d.Scale(span / 2))
		stops = placedStops(g, span)
		along = func(p geom.Vec2) float32 { return p.Sub(start).Dot(d) }
	}
	length := stops[len(stops)-1].at
	if !g.Repeating {
		return stops, length, along
	}
	period := length - stops[0].at
	window := periodWindow(stops)
	wound := func(p geom.Vec2) float32 {
		s := float64(along(p))
		if period <= 0 {
			return 0
		}
		u := math.Mod(s, float64(period))
		if u < 0 {
			u += float64(period)
		}

		return float32(u)
	}

	return window, period, wound
}

// drawGradient is g's picture, w by h device pixels over size points.
func drawGradient(g *computed.Gradient, size geom.Vec2, scale float32, w, h int) *twod.Texture {
	stops, _, along := lineOf(g, geom.Rect{W: size.X, H: size.Y})
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for j := range h {
		for i := range w {
			p := geom.V2((float32(i)+0.5)/scale, (float32(j)+0.5)/scale)
			c := colourAt(stops, along(p))
			at := (j*w + i) * 4
			for k, v := range c {
				img.Pix[at+k] = uint8(math.Round(float64(min(max(v, 0), 1)) * 255))
			}
		}
	}

	return twod.NewTexture(img, twod.Encoded())
}

// pictureKey tells one gradient picture from another: the gradient, its
// stops included, and its size in pixels.
type pictureKey struct {
	gradient string
	w, h     int
}

func pictureKeyOf(g *computed.Gradient, size geom.Vec2, w, h int) pictureKey {
	b := fmt.Appendf(nil, "%d|%t|%g|%v|%v|%t|%d|%t|%v|%g|%g|",
		g.Kind, g.Repeating, g.Angle, g.Corner, g.At, g.Circle, g.Size, g.Sized, g.Radii, size.X, size.Y)
	for _, s := range g.Stops {
		b = fmt.Appendf(b, "%v|%v|%t|%t|", s.Color, s.At, s.Placed, s.Hint)
	}

	return pictureKey{gradient: string(b), w: w, h: h}
}

// pictureCache keeps the gradient pictures drawn so far, let go all at
// once past pictureCap pictures or pictureBytesCap bytes.
type pictureCache struct {
	mu      sync.Mutex
	entries map[pictureKey]*twod.Texture
	bytes   int
	// hits and misses count the pictures asked for that were held and
	// were not, drops those let go past the caps.
	hits, misses, drops uint64
}

const (
	pictureCap      = 64
	pictureBytesCap = 32 << 20
)

// gradientPictures are the gradient pictures every paint shares.
//
//nolint:gochecknoglobals // one picture per gradient and size, whichever Document draws it
var gradientPictures = sharedPictureCache()

// sharedPictureCache is a picture cache listed in caches.Shared.
func sharedPictureCache() *pictureCache {
	c := &pictureCache{}
	caches.Shared.Add(c)

	return c
}

// picture is g drawn w by h over size at scale, made once.
func (c *pictureCache) picture(g *computed.Gradient, size geom.Vec2, scale float32, w, h int) *twod.Texture {
	key := pictureKeyOf(g, size, w, h)
	c.mu.Lock()
	defer c.mu.Unlock()
	if tex, ok := c.entries[key]; ok {
		c.hits++

		return tex
	}
	c.misses++

	if len(c.entries) >= pictureCap || c.bytes >= pictureBytesCap {
		c.drops += uint64(len(c.entries))
		c.letGo()
	}
	if c.entries == nil {
		c.entries = map[pictureKey]*twod.Texture{}
	}

	tex := drawGradient(g, size, scale, w, h)
	c.entries[key] = tex
	c.bytes += rampBytes(tex)

	return tex
}

// letGo forgets every picture; the caller holds the lock.
func (c *pictureCache) letGo() {
	c.entries = nil
	c.bytes = 0
}

// Stats is what the cache holds and did (caches.Cache): the limit is
// pictures, the bytes their pixels.
func (c *pictureCache) Stats() caches.Stats {
	c.mu.Lock()
	defer c.mu.Unlock()

	return caches.Stats{
		Name:    "gradient pictures",
		Entries: len(c.entries),
		Bytes:   c.bytes,
		Limit:   pictureCap,
		Hits:    c.hits,
		Misses:  c.misses,
		Drops:   c.drops,
	}
}

// Empty lets every picture go and starts the counts over.
func (c *pictureCache) Empty() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.letGo()
	c.hits, c.misses, c.drops = 0, 0, 0
}
