package cascade

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// resolveTrack is one track size on the element, never below zero.
func (x *ctx) resolveTrack(s values.Track) computed.Track {
	return computed.Track{
		Min: x.resolveLength(s.Min).NotBelowZero(),
		Max: x.resolveLength(s.Max).NotBelowZero(),
	}
}

// resolveAutoTracks is grid-auto-columns or grid-auto-rows on the element.
func (x *ctx) resolveAutoTracks(list []values.Track) []computed.Track {
	out := make([]computed.Track, len(list))
	for i, s := range list {
		out[i] = x.resolveTrack(s)
	}

	return out
}

// resolveTrackList is a track list on the element: each entry's tracks
// resolved, its count and line names as read.
func (x *ctx) resolveTrackList(list []values.TrackRepeat) []computed.TrackRepeat {
	if list == nil {
		return nil
	}

	out := make([]computed.TrackRepeat, len(list))
	for i, s := range list {
		r := computed.TrackRepeat{Count: s.Count, Repeated: s.Repeated, Before: s.Before, After: s.After, Names: s.Names}
		r.Tracks = make([]computed.Track, len(s.Tracks))
		for j, t := range s.Tracks {
			r.Tracks[j] = x.resolveTrack(t)
		}
		out[i] = r
	}

	return out
}

// resolveImageWidths is a border or mask image's four widths on the
// element: a length in pixels, a percentage, or both mixed.
func (x *ctx) resolveImageWidths(s [4]values.ImageWidth) computed.Sides[computed.ImageWidth] {
	return computed.Sides[computed.ImageWidth]{
		Top:    x.resolveImageWidth(s[0]),
		Right:  x.resolveImageWidth(s[1]),
		Bottom: x.resolveImageWidth(s[2]),
		Left:   x.resolveImageWidth(s[3]),
	}
}

// boundedTimes is n, a number of border widths worked out on the element,
// held between 0 and the cap of lengths, so that calc(infinity) border
// widths never overflow the border and a negative count is none.
func boundedTimes(n float32) float32 {
	return max(0, min(n, computed.MaxLength))
}

// resolveImageWidth is one image width on the element.
func (x *ctx) resolveImageWidth(s values.ImageWidth) computed.ImageWidth {
	switch {
	case s.Auto:
		return computed.ImageWidth{Kind: computed.WidthAuto}
	case s.Times && s.Math != nil:
		return computed.ImageWidth{Kind: computed.WidthTimes, V: boundedTimes(x.resolveNumber(*s.Math))}
	case s.Times:
		return computed.ImageWidth{Kind: computed.WidthTimes, V: s.Value}
	case s.Pct:
		return computed.ImageWidth{Kind: computed.WidthPercent, V: s.Value}
	}

	l := x.resolveLength(s.Length)
	switch {
	case l.IsPercent && l.Px != 0:
		return computed.ImageWidth{Kind: computed.WidthMixed, V: l.Px, Pct: l.Percent}
	case l.IsPercent:
		return computed.ImageWidth{Kind: computed.WidthPercent, V: l.Percent}
	}

	return computed.ImageWidth{Kind: computed.WidthLength, V: l.Px}
}
