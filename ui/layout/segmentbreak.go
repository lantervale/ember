package layout

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

// blankChars are the characters white-space collapses into one space.
const blankChars = " \t\r\n\f"

// removedBreaks are the bytes of text that take no room under ws: a line's end in the
// source beside a zero-width space, with the spaces round it, as CSS Text removes it, so
// a language written without spaces gets none where its source wraps. nil for none.
func removedBreaks(text string, ws computed.WhiteSpace) map[int]bool {
	if !collapses(ws) || ws.KeepsBreaks() || !strings.Contains(text, zeroWidthSpace) || !strings.Contains(text, "\n") {
		return nil
	}

	removed := map[int]bool{}
	for start := 0; start < len(text); start++ {
		rest := text[start:]
		blank := rest[:len(rest)-len(strings.TrimLeft(rest, blankChars))]
		if blank == "" {
			continue
		}

		end := start + len(blank)
		beside := strings.HasSuffix(text[:start], zeroWidthSpace) || strings.HasPrefix(text[end:], zeroWidthSpace)
		if beside && strings.Contains(blank, "\n") {
			for at := start; at < end; at++ {
				removed[at] = true
			}
		}
		start = end
	}

	return removed
}
