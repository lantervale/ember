package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// readTrack reads one track size.
func readTrack(c Component) values.Track {
	if c.Kind == Function && strings.EqualFold(c.Text, "minmax") {
		args := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
		lower, _ := readLength(args[0][0])
		upper, _ := readLength(args[1][0])

		return values.Track{Min: lower, Max: upper}
	}
	l, _ := readLength(c)

	return values.Track{Min: l, Max: l}
}

// readAutoTracks reads grid-auto-columns or grid-auto-rows: one track
// size or more.
func readAutoTracks(v []Component) ([]values.Track, bool) {
	if len(v) == 0 {
		return nil, false
	}

	out := make([]values.Track, len(v))
	for i, c := range v {
		out[i] = readTrack(c)
	}

	return out, true
}

// readTrackList reads a track list: none, or track sizes, repeat()s and
// line names.
func readTrackList(v []Component) []values.TrackRepeat {
	if isWord(v[0], kwNone) {
		return nil
	}

	var out []values.TrackRepeat
	var before []string
	for _, c := range v {
		switch {
		case c.Kind == LBracket:
			before = lineNames(c)
			continue
		case c.Kind != Function || !strings.EqualFold(c.Text, kwRepeat):
			out = append(out, values.TrackRepeat{Count: 1, Tracks: []values.Track{readTrack(c)}, Before: before})
			before = nil
			continue
		}
		out = append(out, readRepeat(c, before))
		before = nil
	}
	out[len(out)-1].After = before

	return out
}

// readRepeat reads one repeat(): its count, and its tracks with the line
// names round them.
func readRepeat(c Component, before []string) values.TrackRepeat {
	args := items(c.Args)
	count, _ := countOf(args[0])
	r := values.TrackRepeat{Count: count, Repeated: true, Before: before}
	switch {
	case isWord(args[0], "auto-fill"):
		r.Count = computed.AutoFill
	case isWord(args[0], "auto-fit"):
		r.Count = computed.AutoFit
	}

	var names []string
	named := false
	for _, t := range args[2:] {
		if t.Kind == LBracket {
			names, named = lineNames(t), true
			continue
		}
		r.Names = append(r.Names, names)
		r.Tracks = append(r.Tracks, readTrack(t))
		names = nil
	}
	if r.Names = append(r.Names, names); !named {
		r.Names = nil
	}

	return r
}

// readTemplate reads grid-template-columns or -rows.
func readTemplate(v []Component) (values.Template, bool) {
	if len(v) == 0 {
		return values.Template{}, false
	}
	if isWord(v[0], kwSubgrid) {
		return values.Template{Subgrid: true, Lines: subgridNames(v[1:])}, true
	}

	return values.Template{Tracks: readTrackList(v)}, true
}

// subgridNames are a subgrid's names of its lines, an entry a bracket or a
// repeat() of them.
func subgridNames(v []Component) []computed.TrackRepeat {
	var out []computed.TrackRepeat
	for _, c := range v {
		if c.Kind == LBracket {
			out = append(out, computed.TrackRepeat{Count: 1, Names: [][]string{lineNames(c)}})
			continue
		}
		args := items(c.Args)
		count, _ := countOf(args[0])
		r := computed.TrackRepeat{Count: count}
		if isWord(args[0], "auto-fill") {
			r.Count = computed.AutoFill
		}
		for _, n := range args[2:] {
			r.Names = append(r.Names, lineNames(n))
		}
		out = append(out, r)
	}
	return out
}

// lineNames are the names in a bracket, nil for none.
func lineNames(c Component) []string {
	var out []string
	for _, n := range items(c.Args) {
		out = append(out, n.Text)
	}
	return out
}

// numberMaths reports a math function of numbers alone, calc(2) or
// random(1, 3): a number of border widths, as a bare number is.
func numberMaths(c Component) bool {
	if c.Kind != Function {
		return false
	}
	d, err := parseDim(c)

	return err == nil && d.Type() == typeNumber
}

// readImageWidths reads one to four image widths into the four sides, as
// the margins' shorthand assigns them; a math function of numbers is a
// number of border widths, as a bare number is.
func readImageWidths(v []Component) ([4]values.ImageWidth, bool) {
	if len(v) == 0 || len(v) > 4 {
		return [4]values.ImageWidth{}, false
	}

	w := make([]values.ImageWidth, 0, len(v))
	for _, c := range v {
		switch {
		case isWord(c, "auto"):
			w = append(w, values.ImageWidth{Auto: true})
		case c.Kind == Number:
			w = append(w, values.ImageWidth{Times: true, Value: float32(c.Num)})
		case c.Kind == Percentage:
			w = append(w, values.ImageWidth{Pct: true, Value: float32(c.Num)})
		case numberMaths(c):
			d, _ := parseDim(c)
			w = append(w, values.ImageWidth{Times: true, Math: &d})
		default:
			l, _ := readLength(c)
			w = append(w, values.ImageWidth{Length: l})
		}
	}
	pick := [4][4]int{{0, 0, 0, 0}, {0, 1, 0, 1}, {0, 1, 2, 1}, {0, 1, 2, 3}}[len(w)-1]

	return [4]values.ImageWidth{w[pick[0]], w[pick[1]], w[pick[2]], w[pick[3]]}, true
}
