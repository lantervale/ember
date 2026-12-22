package gpu

import (
	"fmt"
	"unsafe"

	"github.com/lantervale/ember/internal/draw"
)

// maxBuffer is the largest buffer WebGPU grants a device that asks for no
// more, in bytes: 256 MiB. A larger one is invalid, and submitting work
// that reads it aborts the process (decision 0296).
const maxBuffer = 256 << 20

// room is what is left of a window's buffers, in bytes.
type room struct{ vertices, indices, uniforms int }

func wholeRoom() room { return room{maxBuffer, maxBuffer, maxBuffer} }

// part is how much of a list is drawn: its first vertices and indices,
// and the batches that read them.
type part struct {
	vertices, indices int
	batches           []draw.Batch
}

func (p part) vertexBytes() int { return p.vertices * int(unsafe.Sizeof(draw.Vertex{})) }

func (p part) indexBytes() int { return p.indices * int(unsafe.Sizeof(uint32(0))) }

func (p part) uniformBytes() int { return len(p.batches) * uniformStride }

// fits reports whether p fits in what is left.
func (r room) fits(p part) bool {
	return align(p.vertexBytes(), bufferAlign) <= r.vertices &&
		align(p.indexBytes(), bufferAlign) <= r.indices &&
		p.uniformBytes() <= r.uniforms
}

// take is what is left once p is in.
func (r room) take(p part) room {
	return room{
		vertices: r.vertices - align(p.vertexBytes(), bufferAlign),
		indices:  r.indices - align(p.indexBytes(), bufferAlign),
		uniforms: r.uniforms - p.uniformBytes(),
	}
}

// fit is the part of c that fits in r: all of it, or else its first
// batches, the last cut to whole triangles, with what is wrong.
func (r room) fit(c *draw.List) (part, error) {
	whole := part{vertices: len(c.Vertices), indices: len(c.Indices), batches: c.Batches}
	if r.fits(whole) {
		return whole, nil
	}

	err := fmt.Errorf(
		"a frame draws more than the GPU's buffers hold, and shows only in part: a list of %d vertices in %d batches",
		len(c.Vertices), len(c.Batches),
	)
	most := r.vertices / bufferAlign * bufferAlign / int(unsafe.Sizeof(draw.Vertex{}))
	indices := min(r.indices/bufferAlign*bufferAlign/int(unsafe.Sizeof(uint32(0))), len(c.Indices))
	batches := min(r.uniforms/uniformStride, len(c.Batches))

	var cut part
	for _, b := range c.Batches[:batches] {
		count := 0
		for count+3 <= b.Count && b.First+count+3 <= indices {
			last := triangleEnd(c.Indices[b.First+count:])
			if last > most {
				break
			}
			cut.vertices = max(cut.vertices, last)
			count += 3
		}

		complete := count == b.Count
		b.Count = count
		cut.batches = append(cut.batches, b)
		cut.indices = max(cut.indices, b.First+count)
		if !complete {
			break
		}
	}

	if cut.indices == 0 {
		return part{}, err
	}

	return cut, err
}

// triangleEnd is how many vertices the first triangle of indices needs.
func triangleEnd(indices []uint32) int {
	return int(max(indices[0], indices[1], indices[2])) + 1
}
