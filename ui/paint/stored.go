package paint

import (
	"image"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/exif"
)

// unturned keeps each texture's picture as stored while the texture
// lives.
//
//nolint:gochecknoglobals // a cache every paint shares, under its mutex
var unturned derived[storedCopy]

type storedCopy struct {
	tex *twod.Texture
	// of and version are the upright picture the copy was made from.
	of      image.Image
	version uint64
}

// stored is tex, a picture turned upright by orientation, as its pixels
// are stored: what image-orientation: none shows. It is made once, and
// again when tex has a new picture; tex itself for a picture that wasn't
// turned, or a render texture with no picture to turn back.
func stored(tex *twod.Texture, orientation int) *twod.Texture {
	if tex.Image == nil || orientation == exif.Upright {
		return tex
	}
	unturned.mu.Lock()
	defer unturned.mu.Unlock()
	if s, ok := unturned.get(tex); ok && s.of == tex.Image && s.version == tex.Version() {
		return s.tex
	}
	back := exif.Turn(tex.Image, exif.Stored(orientation))
	natural := tex.Size()
	if exif.Swaps(orientation) {
		natural = geom.V2(natural.Y, natural.X)
	}
	opts := []twod.TextureOption{twod.Natural(natural.X, natural.Y)}
	if tex.Encoded() {
		opts = append(opts, twod.Encoded())
	}
	made := twod.NewTexture(back, opts...)
	made.Filter = tex.Filter
	made.Repeat = tex.Repeat
	unturned.put(tex, storedCopy{tex: made, of: tex.Image, version: tex.Version()})

	return made
}
