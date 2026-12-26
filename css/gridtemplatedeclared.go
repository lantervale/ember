//ember:token-free
package css

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// The text of grid-template-columns and -rows from their value alone, "" for one
// it cannot say.

// templateDeclared is a template as a declaration says it.
func templateDeclared(s values.Template) string {
	if s.Subgrid {
		return subgridDeclared(s.Lines)
	}
	if len(s.Tracks) == 0 {
		return kwNone
	}

	var parts []string
	for _, entry := range s.Tracks {
		tracks := trackRepeatDeclared(entry)
		if tracks == "" {
			return ""
		}
		if entry.Before != nil {
			parts = append(parts, lineNamesDeclared(entry.Before))
		}
		parts = append(parts, tracks)
		if entry.After != nil {
			parts = append(parts, lineNamesDeclared(entry.After))
		}
	}

	return strings.Join(parts, " ")
}

// trackRepeatDeclared is one track, or a repeat() of them with the names of its
// lines.
func trackRepeatDeclared(entry values.TrackRepeat) string {
	if !entry.Repeated {
		return tracksDeclared(entry.Tracks)
	}

	var parts []string
	for i, track := range entry.Tracks {
		if entry.Names != nil && entry.Names[i] != nil {
			parts = append(parts, lineNamesDeclared(entry.Names[i]))
		}
		size := trackDeclared(track)
		if size == "" {
			return ""
		}
		parts = append(parts, size)
	}
	if last := len(entry.Tracks); entry.Names != nil && entry.Names[last] != nil {
		parts = append(parts, lineNamesDeclared(entry.Names[last]))
	}

	return repeatDeclared(entry.Count, parts)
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
