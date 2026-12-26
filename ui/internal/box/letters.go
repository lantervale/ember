package box

import (
	"github.com/lantervale/ember/geom"
)

// sameLine is how far apart two fragments of one line may start, in points.
const sameLine = 0.5

// Letters is the room of the letters in line, one of text run b's lines in its space: as
// tall as the ascent and the descent of its font, m, round the line's baseline. Without a
// baseline there, it is in the middle of the line. The lines of a vertical text run are
// columns, and stay as they are.
func (b *Box) Letters(line geom.Rect, m Metrics) geom.Rect {
	if b.Style.Mode.Vertical() {
		return line
	}

	letters := line
	letters.H = m.Ascent + m.Descent
	letters.Y += (line.H - letters.H) / 2
	for _, f := range b.Lines {
		if d := f.Rect.Y - line.Y; -sameLine < d && d < sameLine {
			letters.Y = f.Baseline - m.Ascent
			break
		}
	}

	return letters
}
