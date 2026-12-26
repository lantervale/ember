package style

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// Track is the size of a grid's row or column: Fr, TrackOf or MinMax.
type Track = values.Track

// Fr is shares of the room the other tracks leave, split among those that ask.
//
//go:noinline
func Fr(shares float64) Track {
	flexible := values.NewSize(computed.Fixed, values.Flexes(shares))

	return Track{
		Min: flexible,
		Max: flexible,
	}
}

// TrackOf is a track of one size: a length, a percentage, Auto, MinContent or
// MaxContent.
//
//go:noinline
func TrackOf(size Size) Track {
	return Track{
		Min: size,
		Max: size,
	}
}

// MinMax is a track no smaller than smallest, that grows as largest does. Of a
// largest that is itself a MinMax, its largest alone counts.
//
//go:noinline
func MinMax(smallest Size, largest Track) Track {
	return Track{
		Min: smallest,
		Max: largest.Max,
	}
}

// TrackList is what GridTemplateColumns takes: a grid's columns, or its rows, in
// order.
type TrackList = values.Template

// NoTracks leaves a grid to make its tracks as its items need them.
//
//nolint:gochecknoglobals // a constant of a struct type
var NoTracks = TrackList{}

// Tracks are tracks side by side, NoTracks for none.
//
//go:noinline
func Tracks(tracks ...Track) TrackList {
	if len(tracks) == 0 {
		return NoTracks
	}

	entries := make([]values.TrackRepeat, len(tracks))
	for i, track := range tracks {
		entries[i] = values.TrackRepeat{
			Count:  1,
			Tracks: []Track{track},
		}
	}

	return TrackList{Tracks: entries}
}

// Repeat is tracks, count times over, from 1.
//
//go:noinline
func Repeat(count int, tracks ...Track) TrackList {
	// A count below 0 is one of the engine's marks, AutoFill's or AutoFit's.
	times := max(count, 0)

	return repeated(times, tracks)
}

func repeated(count int, tracks []Track) TrackList {
	entry := values.TrackRepeat{
		Count:    count,
		Repeated: true,
		Tracks:   tracks,
	}

	return TrackList{Tracks: []values.TrackRepeat{entry}}
}

// AutoFill is tracks as many times as the grid has room for. An Fr goes in a MinMax
// whose smallest is a length or a percentage, for the grid to count them.
//
//go:noinline
func AutoFill(tracks ...Track) TrackList {
	return repeated(computed.AutoFill, tracks)
}

// AutoFit is AutoFill, the tracks with no item closed.
//
//go:noinline
func AutoFit(tracks ...Track) TrackList {
	return repeated(computed.AutoFit, tracks)
}

// TrackListValue is what GridTemplateColumns is given: a TrackList, a keyword of the
// cascade, or a late value.
type TrackListValue interface {
	TrackList | Keyword | *Late[TrackList]
}

// GridTemplateColumns are the columns of a grid.
//
//go:noinline
func GridTemplateColumns[V TrackListValue](value V) Declaration {
	return declare[TrackList]("grid-template-columns", value)
}

// GridTemplateRows are the rows of a grid.
//
//go:noinline
func GridTemplateRows[V TrackListValue](value V) Declaration {
	return declare[TrackList]("grid-template-rows", value)
}

// AutoTracksValue is what GridAutoRows is given: a Track, several that follow one
// another over and over, a keyword of the cascade, or a late value.
type AutoTracksValue interface {
	Track | []Track | Keyword | *Late[[]Track]
}

// GridAutoRows are the rows a grid makes for the items its template has no row for.
//
//go:noinline
func GridAutoRows[V AutoTracksValue](value V) Declaration {
	const name = "grid-auto-rows"

	track, single := any(value).(Track)
	if single {
		return declare[[]Track](name, []Track{track})
	}

	return declare[[]Track](name, value)
}

// GridLine is where an item of a grid starts or ends: Line, Span or AutoLine.
type GridLine = values.GridLine

// AutoLine leaves an item's place to the grid.
//
//nolint:gochecknoglobals // a constant of a struct type
var AutoLine = GridLine{}

// Line is a line of the grid by its number: 1 is the first, -1 the last of those the
// template gives.
//
//go:noinline
func Line(number int) GridLine {
	return GridLine{
		Numbered: true,
		N:        wholeNumber(number),
	}
}

// Span is as many tracks from the item's other end, from 1.
//
//go:noinline
func Span(tracks int) GridLine {
	return GridLine{
		Span:     true,
		Numbered: true,
		N:        wholeNumber(tracks),
	}
}

// GridLineValue is what GridColumn is given for each end: a GridLine, a keyword of
// the cascade, or a late value.
type GridLineValue interface {
	GridLine | Keyword | *Late[GridLine]
}

// GridColumnStart is the line an item starts at, across the grid.
//
//go:noinline
func GridColumnStart[V GridLineValue](value V) Declaration {
	return declare[GridLine]("grid-column-start", value)
}

// GridColumnEnd is the line an item ends at, across the grid.
//
//go:noinline
func GridColumnEnd[V GridLineValue](value V) Declaration {
	return declare[GridLine]("grid-column-end", value)
}

// GridColumn is GridColumnStart and GridColumnEnd in one call.
//
//go:noinline
func GridColumn[S, E GridLineValue](start S, end E) Group {
	return Group{
		GridColumnStart(start),
		GridColumnEnd(end),
	}
}

// GridRowStart is the line an item starts at, down the grid.
//
//go:noinline
func GridRowStart[V GridLineValue](value V) Declaration {
	return declare[GridLine]("grid-row-start", value)
}

// GridRowEnd is the line an item ends at, down the grid.
//
//go:noinline
func GridRowEnd[V GridLineValue](value V) Declaration {
	return declare[GridLine]("grid-row-end", value)
}

// GridRow is GridRowStart and GridRowEnd in one call.
//
//go:noinline
func GridRow[S, E GridLineValue](start S, end E) Group {
	return Group{
		GridRowStart(start),
		GridRowEnd(end),
	}
}
