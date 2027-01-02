package fonts

import (
	"unicode/utf8"

	"github.com/lantervale/ember/internal/computed"
)

// capitalsAmid is AdvanceAmid for a text drawn in runs, small capitals being made of a smaller face
// in f: its first run is shaped with the end of lead and its last with the start of trail, where
// these are of one case and drawn in the same font.
func (s *Set) capitalsAmid(f computed.Font, runs []computed.CapsRun, lead, trail string) float32 {
	before, after := "", ""
	if beside := f.SmallCaps(endOf(lead)); len(beside) > 0 {
		before = shapedWith(beside[len(beside)-1], runs[0])
	}
	if beside := f.SmallCaps(startOf(trail)); len(beside) > 0 {
		after = shapedWith(beside[0], runs[len(runs)-1])
	}

	var w float32
	for i, run := range runs {
		held, next := "", ""
		if i == 0 {
			held = before
		}
		if i == len(runs)-1 {
			next = after
		}
		w += s.AdvanceAmid(run.Font, run.Text, held, next, "", "")
	}

	return w
}

// shapedWith is the text of beside, a run next to run, where the two are shaped as one: of one
// case, and drawn in one font.
func shapedWith(beside, run computed.CapsRun) string {
	if beside.Lower != run.Lower || beside.Font.Size != run.Font.Size || beside.Font.Features != run.Font.Features {
		return ""
	}

	return beside.Text
}

// besideLength is how many bytes of a text, at most, are shaped with what stands beside it: all
// that a kerned pair or a ligature takes, in a text of any length.
const besideLength = 32

func endOf(text string) string {
	from := max(len(text)-besideLength, 0)
	for from < len(text) && !utf8.RuneStart(text[from]) {
		from++
	}

	return text[from:]
}

func startOf(text string) string {
	to := min(len(text), besideLength)
	for to < len(text) && !utf8.RuneStart(text[to]) {
		to--
	}

	return text[:to]
}
