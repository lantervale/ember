package css

import "strings"

// The specified forms of grid-template and grid, as Chrome serializes
// them from the longhands they set: none for no rows, columns nor areas,
// the rows between the areas' strings without their auto heights, and
// grid's auto-flow on the side its flow goes, or its template where the
// flow and the implicit sizes are the initial ones.

var _ = func() bool {
	specifiedForm("grid-template", gridTemplateSpecified)
	specifiedForm(shortGrid, gridSpecified)
	return true
}()

const (
	propTemplateRows    = "grid-template-rows"
	propTemplateColumns = "grid-template-columns"
	propTemplateAreas   = "grid-template-areas"
)

func gridTemplateSpecified(v []Component) string {
	if globalKeyword(v) != "" {
		return spelledLower(v)
	}
	long, err := expand("grid-template", items(v))
	if err != nil {
		return spelled(items(v))
	}
	return templateText(long)
}

func gridSpecified(v []Component) string {
	if globalKeyword(v) != "" {
		return spelledLower(v)
	}
	long, err := expand(shortGrid, items(v))
	if err != nil {
		return spelled(items(v))
	}
	flow := autoFlowSpecified(long["grid-auto-flow"])
	autoRows := tracksSpecified(long["grid-auto-rows"])
	autoColumns := tracksSpecified(long["grid-auto-columns"])
	if flow == kwRow && autoRows == kwAuto && autoColumns == kwAuto {
		return templateText(long)
	}
	return autoFlowText(long, flow, autoRows, autoColumns)
}

// templateText is grid-template from its longhands in long: none, rows /
// columns, or the areas' strings each with its row's height and the
// names of its lines, then the columns.
func templateText(long map[string][]Component) string {
	rows := tracksSpecified(long[propTemplateRows])
	columns := tracksSpecified(long[propTemplateColumns])
	areas, err := areaRows(items(long[propTemplateAreas]))
	if err != nil {
		if rows == kwNone && columns == kwNone {
			return kwNone
		}
		return rows + " / " + columns
	}

	text := areaRowsText(long[propTemplateRows], areas)
	if columns == kwNone {
		return text
	}
	return text + " / " + columns
}

// areaRowsText is each row of areas as its string, then its height but
// for auto, the names of the lines between them where they have some.
func areaRowsText(tracks []Component, areas [][]string) string {
	var words []string
	row := 0
	for _, c := range items(tracks) {
		if c.Kind == LBracket {
			if len(items(c.Args)) > 0 {
				words = append(words, trackSpecified(c))
			}
			continue
		}
		if row < len(areas) {
			words = append(words, quotedRow(areas[row]))
		}
		row++
		if !isWord(c, kwAuto) {
			words = append(words, trackSpecified(c))
		}
	}
	return strings.Join(words, " ")
}

// autoFlowText is grid with auto-flow on the side of its flow, the
// implicit sizes after it but for auto; "" where the longhands in long
// hold more than that form can say.
func autoFlowText(long map[string][]Component, flow, autoRows, autoColumns string) string {
	if _, err := areaRows(items(long[propTemplateAreas])); err == nil {
		return ""
	}
	rows := tracksSpecified(long[propTemplateRows])
	columns := tracksSpecified(long[propTemplateColumns])
	dense := strings.HasSuffix(flow, "dense")
	if strings.HasPrefix(flow, kwColumn) {
		if columns != kwNone || autoRows != kwAuto {
			return ""
		}
		return rows + " / " + autoFlowWords(dense, autoColumns)
	}

	if rows != kwNone || autoColumns != kwAuto {
		return ""
	}
	return autoFlowWords(dense, autoRows) + " / " + columns
}

// autoFlowWords is auto-flow, dense where the flow is, and the implicit
// sizes but for auto.
func autoFlowWords(dense bool, sizes string) string {
	words := []string{"auto-flow"}
	if dense {
		words = append(words, "dense")
	}
	if sizes != kwAuto {
		words = append(words, sizes)
	}
	return strings.Join(words, " ")
}

// spelledLower is a global keyword as Chrome writes it: in lower case.
func spelledLower(v []Component) string {
	return strings.ToLower(spelled(items(v)))
}
