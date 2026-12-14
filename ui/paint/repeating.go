package paint

import "github.com/lantervale/ember/twod"

// wrapped keeps each texture's repeating copy while the texture lives.
//
//nolint:gochecknoglobals // a cache every paint shares, under its mutex
var wrapped derived[*twod.Texture]

// repeating is tex read past its edges as its own copies, so one draw
// tiles a box with it however small it is: a copy sharing its picture,
// sampled as tex is, made once, given tex's new picture and touched
// whenever tex has been since, so the GPU uploads it again. A texture
// that repeats already, or a render texture with no picture to share,
// stays as it is.
func repeating(tex *twod.Texture) *twod.Texture {
	if tex.Image == nil || tex.Repeat {
		return tex
	}
	wrapped.mu.Lock()
	defer wrapped.mu.Unlock()
	c, ok := wrapped.get(tex)
	if !ok {
		natural := tex.Size()
		opts := []twod.TextureOption{twod.Natural(natural.X, natural.Y)}
		if tex.Encoded() {
			opts = append(opts, twod.Encoded())
		}
		c = twod.NewTexture(tex.Image, opts...)
		c.Filter = tex.Filter
		c.Repeat = true
		wrapped.put(tex, c)
	}
	follow(c, tex)

	return c
}

// follow gives c, a copy made of tex, tex's picture when tex has a new
// one, and touches it whenever tex has been touched since, so the GPU
// uploads the copy again.
func follow(c, tex *twod.Texture) {
	if c.Image != tex.Image {
		c.Image = tex.Image
		c.Touch()
	}
	for c.Version() < tex.Version() {
		c.Touch()
	}
}
