package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// specifiedTrack is one grid track size as declared: a length-percentage
// or a sizing keyword for both bounds, or minmax()'s two.
type specifiedTrack struct {
	min, max specifiedLength
}

// readTrack reads one track size.
func readTrack(c Component) specifiedTrack {
	if c.Kind == Function && strings.EqualFold(c.Text, "minmax") {
		args := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
		lower, _ := readLength(args[0][0])
		upper, _ := readLength(args[1][0])

		return specifiedTrack{min: lower, max: upper}
	}
	l, _ := readLength(c)

	return specifiedTrack{min: l, max: l}
}

// readAutoTracks reads grid-auto-columns or grid-auto-rows: one track
// size or more.
func readAutoTracks(v []Component) ([]specifiedTrack, bool) {
	if len(v) == 0 {
		return nil, false
	}

	out := make([]specifiedTrack, len(v))
	for i, c := range v {
		out[i] = readTrack(c)
	}

	return out, true
}

// specifiedTrackRepeat is one entry of a track list as declared: its
// tracks repeated Count times (1 for no repeat()), or auto-fill and
// auto-fit, and the line names round them, as computed.TrackRepeat holds
// them once resolved.
type specifiedTrackRepeat struct {
	count    int
	repeated bool
	tracks   []specifiedTrack
	before   []string
	after    []string
	names    [][]string
}

// readTrackList reads a track list: none, or track sizes, repeat()s and
// line names.
func readTrackList(v []Component) []specifiedTrackRepeat {
	if isWord(v[0], kwNone) {
		return nil
	}

	var out []specifiedTrackRepeat
	var before []string
	for _, c := range v {
		switch {
		case c.Kind == LBracket:
			before = lineNames(c)
			continue
		case c.Kind != Function || !strings.EqualFold(c.Text, kwRepeat):
			out = append(out, specifiedTrackRepeat{count: 1, tracks: []specifiedTrack{readTrack(c)}, before: before})
			before = nil
			continue
		}
		out = append(out, readRepeat(c, before))
		before = nil
	}
	out[len(out)-1].after = before

	return out
}

// readRepeat reads one repeat(): its count, and its tracks with the line
// names round them.
func readRepeat(c Component, before []string) specifiedTrackRepeat {
	args := items(c.Args)
	r := specifiedTrackRepeat{count: int(args[0].Num), repeated: true, before: before}
	switch {
	case isWord(args[0], "auto-fill"):
		r.count = computed.AutoFill
	case isWord(args[0], "auto-fit"):
		r.count = computed.AutoFit
	}

	var names []string
	named := false
	for _, t := range args[2:] {
		if t.Kind == LBracket {
			names, named = lineNames(t), true
			continue
		}
		r.names = append(r.names, names)
		r.tracks = append(r.tracks, readTrack(t))
		names = nil
	}
	if r.names = append(r.names, names); !named {
		r.names = nil
	}

	return r
}

// specifiedTemplate is grid-template-columns or -rows as declared: its track
// list, or a subgrid's line names.
type specifiedTemplate struct {
	tracks  []specifiedTrackRepeat
	subgrid bool
	lines   []computed.TrackRepeat
}

// readTemplate reads grid-template-columns or -rows.
func readTemplate(v []Component) (specifiedTemplate, bool) {
	if len(v) == 0 {
		return specifiedTemplate{}, false
	}
	if isWord(v[0], kwSubgrid) {
		return specifiedTemplate{subgrid: true, lines: subgridNames(v[1:])}, true
	}

	return specifiedTemplate{tracks: readTrackList(v)}, true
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
		r := computed.TrackRepeat{Count: int(args[0].Num)}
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

// specifiedImageWidth is one side of a border or mask image's width as
// declared: auto, a number of times the slice, a percentage, or a length.
type specifiedImageWidth struct {
	auto  bool
	times bool
	pct   bool
	value float32
	// math is a number of border widths worked out on the element, a
	// calc() or a random() of numbers; nil where value holds the number.
	math   *Dim
	length specifiedLength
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
func readImageWidths(v []Component) ([4]specifiedImageWidth, bool) {
	if len(v) == 0 || len(v) > 4 {
		return [4]specifiedImageWidth{}, false
	}

	w := make([]specifiedImageWidth, 0, len(v))
	for _, c := range v {
		switch {
		case isWord(c, "auto"):
			w = append(w, specifiedImageWidth{auto: true})
		case c.Kind == Number:
			w = append(w, specifiedImageWidth{times: true, value: float32(c.Num)})
		case c.Kind == Percentage:
			w = append(w, specifiedImageWidth{pct: true, value: float32(c.Num)})
		case numberMaths(c):
			d, _ := parseDim(c)
			w = append(w, specifiedImageWidth{times: true, math: &d})
		default:
			l, _ := readLength(c)
			w = append(w, specifiedImageWidth{length: l})
		}
	}
	pick := [4][4]int{{0, 0, 0, 0}, {0, 1, 0, 1}, {0, 1, 2, 1}, {0, 1, 2, 3}}[len(w)-1]

	return [4]specifiedImageWidth{w[pick[0]], w[pick[1]], w[pick[2]], w[pick[3]]}, true
}
