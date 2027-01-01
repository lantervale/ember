package draw

import (
	"github.com/lantervale/ember/internal/memsize"
	"github.com/lantervale/ember/internal/shape"
)

// Held is about the bytes in memory of what was read of the face's file, not of the file nor of the
// letters drawn (Stats). The layout tables are left out where they are counted, those measuring holds too.
func (f *Face) Held(counted *shape.Font) int {
	if f.layout == counted {
		return f.font.Held()
	}

	return f.font.Held() + f.layout.Held()
}

// held is the bytes of f in memory: its atlas, where each glyph is in that, and the runs shaped.
func (f *Font) held() int {
	bytes := memsize.Struct(f) + memsize.Slice(f.Atlas.Pix)
	bytes += memsize.Map(f.glyphs) + memsize.Map(f.indexed) + memsize.Map(f.shapedRuns)
	for _, runs := range f.shapedRuns {
		bytes += memsize.Map(runs)
		for key, glyphs := range runs {
			bytes += len(key) + memsize.Slice(glyphs)
		}
	}

	return bytes
}
