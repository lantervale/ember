package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/style"
)

// A grid's template tracks, written from the style they show while a
// transition or an animation moves them: tracks, their minmax(), their
// repeat()s and the names of their lines, as Chrome writes them. A
// subgrid, and a track a length cannot be written of, read as declared.

var (
	_ = writes("grid-template-columns", columnTracksText, whileMoving)
	_ = writes("grid-template-rows", rowTracksText, whileMoving)
)

func columnTracksText(s *style.Computed) string {
	if s.Subgrid.Width {
		return ""
	}
	return trackListText(s.Columns)
}

func rowTracksText(s *style.Computed) string {
	if s.Subgrid.Height {
		return ""
	}
	return trackListText(s.Rows)
}

// trackListText is a track list, none for no tracks; "" where one of its
// tracks cannot be written.
func trackListText(list []style.TrackRepeat) string {
	if len(list) == 0 {
		return kwNone
	}
	parts := make([]string, 0, len(list)+1)
	for _, r := range list {
		parts = appendNames(parts, r.Before)
		entry := trackRepeatText(r)
		if entry == "" {
			return ""
		}
		parts = append(parts, entry)
	}
	last := list[len(list)-1]
	parts = appendNames(parts, last.After)
	return strings.Join(parts, " ")
}

// trackRepeatText is one entry of a track list: a track alone, or a
// repeat() of tracks with the names of the lines between them.
func trackRepeatText(r style.TrackRepeat) string {
	alone := r.Count == 1 && len(r.Tracks) == 1 && r.Names == nil
	if alone {
		return trackText(r.Tracks[0])
	}
	count := decimal(float32(r.Count))
	switch r.Count {
	case style.AutoFill:
		count = "auto-fill"
	case style.AutoFit:
		count = "auto-fit"
	}
	var inner []string
	for i, t := range r.Tracks {
		if r.Names != nil {
			inner = appendNames(inner, r.Names[i])
		}
		text := trackText(t)
		if text == "" {
			return ""
		}
		inner = append(inner, text)
	}
	if r.Names != nil {
		inner = appendNames(inner, r.Names[len(r.Tracks)])
	}
	return kwRepeat + "(" + count + ", " + strings.Join(inner, " ") + ")"
}

// trackText is one track: its size, or minmax() of its two; "" for a
// size a length cannot be written of.
func trackText(t style.Track) string {
	if t.Min == t.Max {
		return trackSizeText(t.Min)
	}
	least := trackSizeText(t.Min)
	most := trackSizeText(t.Max)
	if least == "" || most == "" {
		return ""
	}
	return "minmax(" + least + ", " + most + ")"
}

// trackSizeText is one size of a track, fit-content() always with its
// limit.
func trackSizeText(l style.Length) string {
	if l.Kind == style.FitContent {
		limit := lengthPercentValue(l.Px, l.Percent, l.IsPercent)
		return kwFitContent + "(" + limit + ")"
	}
	return lengthValue(l)
}

// appendNames appends the names of a line, in brackets, when it has any.
func appendNames(parts []string, names []string) []string {
	if len(names) == 0 {
		return parts
	}
	return append(parts, "["+strings.Join(names, " ")+"]")
}
