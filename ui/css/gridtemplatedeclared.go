//ember:token-free
package css

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// The text of grid-template-columns and -rows from their value alone, "" for one
// it cannot say.

// templateDeclared is a template as a declaration says it.
func templateDeclared(s specifiedTemplate) string {
	if s.subgrid {
		return subgridDeclared(s.lines)
	}
	if len(s.tracks) == 0 {
		return kwNone
	}

	var parts []string
	for _, entry := range s.tracks {
		tracks := trackRepeatDeclared(entry)
		if tracks == "" {
			return ""
		}
		if entry.before != nil {
			parts = append(parts, lineNamesDeclared(entry.before))
		}
		parts = append(parts, tracks)
		if entry.after != nil {
			parts = append(parts, lineNamesDeclared(entry.after))
		}
	}

	return strings.Join(parts, " ")
}

// trackRepeatDeclared is one track, or a repeat() of them with the names of its
// lines.
func trackRepeatDeclared(entry specifiedTrackRepeat) string {
	if !entry.repeated {
		return tracksDeclared(entry.tracks)
	}

	var parts []string
	for i, track := range entry.tracks {
		if entry.names != nil && entry.names[i] != nil {
			parts = append(parts, lineNamesDeclared(entry.names[i]))
		}
		size := trackDeclared(track)
		if size == "" {
			return ""
		}
		parts = append(parts, size)
	}
	if last := len(entry.tracks); entry.names != nil && entry.names[last] != nil {
		parts = append(parts, lineNamesDeclared(entry.names[last]))
	}

	return repeatDeclared(entry.count, parts)
}

// subgridDeclared is subgrid with the names of its lines.
func subgridDeclared(lines []computed.TrackRepeat) string {
	parts := []string{kwSubgrid}
	for _, line := range lines {
		names := make([]string, len(line.Names))
		for i, bracket := range line.Names {
			names[i] = lineNamesDeclared(bracket)
		}

		if line.Count == 1 && len(names) == 1 {
			parts = append(parts, names[0])
			continue
		}
		parts = append(parts, repeatDeclared(line.Count, names))
	}

	return strings.Join(parts, " ")
}

// repeatDeclared is repeat() of parts, count times.
func repeatDeclared(count int, parts []string) string {
	times := strconv.Itoa(count)
	switch count {
	case computed.AutoFill:
		times = "auto-fill"
	case computed.AutoFit:
		times = "auto-fit"
	}

	return "repeat(" + times + ", " + strings.Join(parts, " ") + ")"
}

// lineNamesDeclared are the names of one line, in their bracket.
func lineNamesDeclared(names []string) string {
	return "[" + strings.Join(names, " ") + "]"
}
