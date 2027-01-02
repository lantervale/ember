package layout

import "strings"

// blankChars are the characters white-space collapses into one space.
const blankChars = " \t\r\n\f"

// removedBreaks are the bytes of run i's text that take no room: a line's end in the source
// beside a zero-width space, with the spaces round it, as CSS Text removes it, so a language
// written without spaces gets none where its source wraps. nil for none. The edges of elements
// and what is out of the flow stand between the two without parting them.
func (c *inlineContent) removedBreaks(i int) map[int]bool {
	text, ws := c.runs[i].text, c.runs[i].st.WhiteSpace
	if !collapses(ws) || ws.KeepsBreaks() || !strings.Contains(text, "\n") {
		return nil
	}

	follows := strings.HasSuffix(c.besideRun(i, -1), zeroWidthSpace)
	precedes := strings.HasPrefix(c.besideRun(i, 1), zeroWidthSpace)
	if !follows && !precedes && !strings.Contains(text, zeroWidthSpace) {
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
		beside := strings.HasSuffix(text[:start], zeroWidthSpace) || strings.HasPrefix(text[end:], zeroWidthSpace) ||
			start == 0 && follows || end == len(text) && precedes
		if beside && strings.Contains(blank, "\n") {
			for at := start; at < end; at++ {
				removed[at] = true
			}
		}
		start = end
	}

	return removed
}

// besideRun is the text of the nearest run that has any on that side of run i, -1 before it and 1
// after, "" where a box stands first.
func (c *inlineContent) besideRun(i, side int) string {
	for k := i + side; k >= 0 && k < len(c.runs); k += side {
		if c.runs[k].atomic != nil {
			return ""
		}
		if c.runs[k].text != "" {
			return c.runs[k].text
		}
	}

	return ""
}
