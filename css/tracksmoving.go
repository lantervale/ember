//ember:token-free
package css

import (
	"strings"
	"unique"

	"github.com/lantervale/ember/internal/computed"
)

// A grid's template tracks, written from the style they show while a
// transition or an animation moves them: tracks, their minmax(), their
// repeat()s and the names of their lines, as Chrome writes them. A
// subgrid, and a track a length cannot be written of, read as declared.

var (
	_ = writes("grid-template-columns", columnTracksText, always)
	_ = writes("grid-template-rows", rowTracksText, always)
)

func columnTracksText(s *computed.Computed) string {
	if s.Subgrid.Width {
		return ""
	}
	return trackListText(s.Columns)
}

func rowTracksText(s *computed.Computed) string {
	if s.Subgrid.Height {
		return ""
	}
	return trackListText(s.Rows)
}

// trackListText is a track list, none for no tracks; "" where one of its
// tracks cannot be written.
func trackListText(list []computed.TrackRepeat) string {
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
func trackRepeatText(r computed.TrackRepeat) string {
	alone := r.Count == 1 && len(r.Tracks) == 1 && r.Names == nil && !r.Repeated
	if alone {
		return trackText(r.Tracks[0])
	}
	count := decimal(float32(r.Count))
	switch r.Count {
	case computed.AutoFill:
		count = "auto-fill"
	case computed.AutoFit:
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
func trackText(t computed.Track) string {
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
// limit, lengths and percentages as gridLengthText.
func trackSizeText(l computed.Length) string {
	calculated := l.Calc != (unique.Handle[computed.Calc]{})
	if l.Kind == computed.FitContent && !calculated {
		limit := gridLengthPercent(l.Px, l.Percent, l.IsPercent)
		return kwFitContent + "(" + limit + ")"
	}
	return gridLengthText(l)
}

// gridLengthText is a length of a grid, a track's or fit-tolerance, as
// Chrome writes it: a length and a percentage by gridLengthPercent.
func gridLengthText(l computed.Length) string {
	plain := l.Kind == computed.Fixed && l.Calc == (unique.Handle[computed.Calc]{})
	if !plain {
		return lengthValue(l)
	}
	return gridLengthPercent(l.Px, l.Percent, l.IsPercent)
}

// gridLengthPercent is px plus percent% as Chrome writes them in a grid:
// in calc(), the length first, each part added with its own sign; a
// length alone never below zero, as a track's size is.
func gridLengthPercent(px, percent float32, isPercent bool) string {
	if !isPercent {
		return lengthPercentValue(max(px, 0), percent, isPercent)
	}
	if px == 0 {
		return lengthPercentValue(px, percent, isPercent)
	}
	return "calc(" + decimal(px) + "px + " + decimal(percent) + "%)"
}

// appendNames appends the names of a line, in brackets, when it has any.
func appendNames(parts []string, names []string) []string {
	if len(names) == 0 {
		return parts
	}
	return append(parts, "["+strings.Join(names, " ")+"]")
}
