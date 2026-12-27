package gpu

import (
	"fmt"
	"strings"
	"unsafe"

	"github.com/lantervale/ember/internal/errlog"
)

// lightsWithin is how many lights a window draws on a device that binds uniform buffers of
// limit bytes at most, 0 for a device that does not say.
func lightsWithin(limit int) int {
	if limit <= 0 {
		return max2DLights
	}
	held := limit / int(unsafe.Sizeof(gpuLight{}))

	return min(held, max2DLights)
}

// holdingLights is src with its array of lights most long: a shader's array longer than the
// buffer bound to it is refused.
func holdingLights(src string, most int) string {
	written := fmt.Sprintf("array<GPULight, %d>", max2DLights)
	if !strings.Contains(src, written) {
		panic("gpu: holdingLights: no array of lights to fit")
	}
	fitted := fmt.Sprintf("array<GPULight, %d>", most)

	return strings.Replace(src, written, fitted, 1)
}

// tellMost says, once, that a window has more lights than it draws.
func (l *lighting) tellMost() {
	if l.toldMost {
		return
	}
	l.toldMost = true

	errlog.Warn(fmt.Sprintf(
		"gpu: a window has more than %d 2D lights, the most this device draws: those after them are left out",
		l.most,
	))
}
