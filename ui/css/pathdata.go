//ember:token-free
package css

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

// lerpPathShape moves two path()s of one fill rule and box whose data
// interpolates; any other two flip.
func lerpPathShape(a, b computed.ClipPath, t float32) (computed.ClipPath, bool) {
	if a.Box != b.Box || a.EvenOdd != b.EvenOdd {
		return a, false
	}
	data, ok := lerpPathData(a.Path, b.Path, t)
	if !ok {
		return a, false
	}
	out := b
	out.Path = data
	return out, true
}

// lerpPathData is t of the way from a to b, path data with every command
// absolute and its numbers spaced, as ember keeps it: the same commands
// in the same order, their numbers moved, an arc's flags those of the
// nearer end. False where the commands differ.
func lerpPathData(a, b string, t float32) (string, bool) {
	from := strings.Fields(a)
	to := strings.Fields(b)
	if len(from) != len(to) {
		return "", false
	}

	out := make([]string, len(from))
	command := ""
	place := 0
	for i := range from {
		if isCommand(from[i]) || isCommand(to[i]) {
			if from[i] != to[i] {
				return "", false
			}
			command, place = from[i], 0
			out[i] = from[i]
			continue
		}
		x, errA := strconv.ParseFloat(from[i], 32)
		y, errB := strconv.ParseFloat(to[i], 32)
		if errA != nil || errB != nil {
			return "", false
		}
		out[i] = pathNumber(command, place, float32(x), float32(y), t)
		place++
	}
	return strings.Join(out, " "), true
}

func isCommand(token string) bool {
	return len(token) == 1 && strings.ContainsAny(token, "MLHVCSQTAZmlhvcsqtaz")
}

// pathNumber is the number at place among command's arguments t of the
// way from x to y: an arc's large-arc and sweep flags, its fourth and
// fifth, are the nearer end's.
func pathNumber(command string, place int, x, y, t float32) string {
	const arcArguments = 7
	isFlag := command == "A" && (place%arcArguments == 3 || place%arcArguments == 4)
	if !isFlag {
		return computed.Decimal(lerpf(x, y, t))
	}
	if t < 0.5 {
		return computed.Decimal(x)
	}
	return computed.Decimal(y)
}
