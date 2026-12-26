package css

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
)

// The specified forms of gaps, flex items, columns, grid lines and grid
// templates, as Chrome
// serializes them: a pair as one value where both are the same, flex's
// three parts always, flex-flow and grid-auto-flow without what they
// leave at its initial value, track lists without empty names, and each
// row of grid-template-areas its cells one space apart.

var _ = func() bool {
	specifiedForm(computed.ShortGap, gapSpecified(computed.ShortGap))
	specifiedForm("grid-gap", gapSpecified("grid-gap"))
	specifiedForm(kwFlex, flexSpecified)
	specifiedForm("flex-flow", flexFlowSpecified)
	specifiedForm("grid-auto-flow", autoFlowSpecified)
	specifiedForm("grid-template-columns", tracksSpecified)
	specifiedForm("grid-template-rows", tracksSpecified)
	specifiedForm("grid-template-areas", areasSpecified)
	specifiedForm("columns", columnsSpecified)
	for name, lines := range properties.Shorthands {
		if !placesGridItems(lines) {
			continue
		}
		specifiedForm(name, gridPlacementSpecified(name))
		for _, line := range lines {
			specifiedForm(line, gridLineSpecified)
		}
	}
	return true
}()

// placesGridItems reports whether longhands are all lines of a grid
// item's placement: grid-row, grid-column and grid-area set only those.
func placesGridItems(longhands []string) bool {
	for _, l := range longhands {
		if !strings.HasPrefix(l, "grid-row-") && !strings.HasPrefix(l, "grid-column-") {
			return false
		}
	}
	return true
}

// columnsSpecified is columns' width and count, an auto left out unless
// both are.
func columnsSpecified(v []Component) string {
	parts, ok := longhandsSpecified("columns", v)
	if !ok {
		return spelled(items(v))
	}
	return columnsText(parts)
}

// gridPlacementSpecified is grid-row, grid-column or grid-area: their
// lines, each as gridLineSpecified writes it, those their start says
// left out.
func gridPlacementSpecified(name string) func(v []Component) string {
	return func(v []Component) string {
		parts, ok := longhandsSpecified(name, v)
		if !ok {
			return spelled(items(v))
		}
		if len(parts) == 4 {
			return gridAreaText(parts)
		}
		return gridLineText(parts)
	}
}

// gridLineSpecified is one grid line: auto, or span, its number and its
// name in that order, a span of 1 with a name written without its 1, a
// math function as calc() of its number where that is known.
func gridLineSpecified(v []Component) string {
	var span bool
	var number, name string
	for _, c := range items(v) {
		switch {
		case isWord(c, kwAuto):
			return kwAuto
		case isWord(c, "span"):
			span = true
		case c.Kind == Number:
			number = strconv.FormatFloat(c.Num, 'f', -1, 64)
		case c.Kind == Function:
			number = c.String()
			if calc, ok := mathChannel(c); ok {
				number = calc
			}
		default:
			name = c.Text
		}
	}
	if span && number == "1" && name != "" {
		number = ""
	}
	var words []string
	if span {
		words = append(words, "span")
	}
	for _, w := range []string{number, name} {
		if w != "" {
			words = append(words, w)
		}
	}
	return strings.Join(words, " ")
}

// longhandsSpecified are the specified forms of the longhands the
// shorthand name splits v into, in shorthands' order; false where v is
// no value of it.
func longhandsSpecified(name string, v []Component) ([]string, bool) {
	physical := name
	if renamed, ok := oldNames[name]; ok {
		physical = renamed
	}
	long, err := expand(physical, items(v))
	if err != nil {
		return nil, false
	}
	names := properties.Shorthands[physical]
	out := make([]string, len(names))
	for i, l := range names {
		out[i] = specified(l, long[l])
	}
	return out, true
}

// gapSpecified is gap or grid-gap: its row and column gaps, one where
// they are the same.
func gapSpecified(name string) func(v []Component) string {
	return func(v []Component) string {
		parts, ok := longhandsSpecified(name, v)
		if !ok {
			return spelled(items(v))
		}
		return pairText(parts)
	}
}

// flexSpecified is flex's grow, shrink and basis, all three always.
func flexSpecified(v []Component) string {
	parts, ok := longhandsSpecified(kwFlex, v)
	if !ok {
		return spelled(items(v))
	}
	return strings.Join(parts, " ")
}

// flexFlowSpecified is flex-flow's direction and wrap: the direction
// alone when the wrap is nowrap, the wrap alone when the direction is
// row and the wrap is not.
func flexFlowSpecified(v []Component) string {
	parts, ok := longhandsSpecified("flex-flow", v)
	if !ok {
		return spelled(items(v))
	}
	direction, wrap := parts[0], parts[1]
	switch {
	case wrap == kwNowrap:
		return direction
	case direction == kwRow:
		return wrap
	}
	return direction + " " + wrap
}

// autoFlowSpecified is grid-auto-flow: row left out beside dense, and
// dense after the direction.
func autoFlowSpecified(v []Component) string {
	direction := ""
	dense := false
	for _, c := range items(v) {
		if isWord(c, "dense") {
			dense = true
			continue
		}
		direction = strings.ToLower(c.Text)
	}
	switch {
	case !dense:
		return direction
	case direction == kwColumn:
		return kwColumn + " dense"
	}
	return "dense"
}

// tracksSpecified is a track list without its empty names, in a
// repeat() too, its parts one space apart and a bare zero 0px. A
// subgrid's names keep their empty brackets: each names a line.
func tracksSpecified(v []Component) string {
	kept := items(v)
	if len(kept) == 0 || !isWord(kept[0], kwSubgrid) {
		kept = withoutEmptyNames(kept)
	}
	words := make([]string, len(kept))
	for i, c := range kept {
		words[i] = trackSpecified(c)
	}
	return strings.Join(words, " ")
}

// trackSpecified is one part of a track list: a size, names or a repeat().
func trackSpecified(c Component) string {
	switch {
	case c.Kind == Number && c.Num == 0:
		return zeroPx
	case c.Kind == LBracket:
		return "[" + spelled(items(c.Args)) + "]"
	}
	return specified("", []Component{c})
}

// withoutEmptyNames is v without its empty brackets, nor the space
// before each.
func withoutEmptyNames(v []Component) []Component {
	out := make([]Component, 0, len(v))
	for _, c := range v {
		if c.Kind == LBracket && len(items(c.Args)) == 0 {
			if len(out) > 0 && out[len(out)-1].Kind == Whitespace {
				out = out[:len(out)-1]
			}
			continue
		}
		if isRepeat(c) {
			c.Args = withoutEmptyNames(c.Args)
		}
		out = append(out, c)
	}
	return trimSpace(out)
}

// areasSpecified is grid-template-areas, each row's cells one space
// apart and a run of dots one dot.
func areasSpecified(v []Component) string {
	rows, err := areaRows(items(v))
	if err != nil {
		return spelled(items(v))
	}
	quoted := make([]string, len(rows))
	for i, row := range rows {
		quoted[i] = quotedRow(row)
	}
	return strings.Join(quoted, " ")
}

// quotedRow is a row of grid-template-areas, its cells one space apart
// and an empty cell a dot.
func quotedRow(row []string) string {
	cells := make([]string, len(row))
	for k, name := range row {
		cells[k] = name
		if name == "" {
			cells[k] = "."
		}
	}
	return strconv.Quote(strings.Join(cells, " "))
}
