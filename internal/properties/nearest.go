package properties

import (
	"maps"
	"slices"
	"strings"
)

// Nearest is the name of a property someone who wrote name most likely meant: the one that
// takes the fewest letters added, taken off, replaced or swapped, two at most and one for a
// name under five letters. "" where there is none.
func Nearest(name string) string {
	written := strings.ToLower(name)
	most := 2
	if len(written) < 5 {
		most = 1
	}

	nearest := ""
	for _, candidate := range allNames() {
		if away := lettersApart(written, candidate); away <= most {
			nearest = candidate
			most = away - 1
		}
	}

	return nearest
}

// allNames are the names a declaration can have, in the order of the alphabet.
func allNames() []string {
	names := slices.Collect(maps.Keys(Known))
	names = slices.AppendSeq(names, maps.Keys(Logical))
	names = slices.AppendSeq(names, maps.Keys(Shorthands))
	slices.Sort(names)

	return names
}

// lettersApart is how many letters are added, taken off, replaced or swapped with the next
// to make to of from.
func lettersApart(from, to string) int {
	apart := make([][]int, len(from)+1)
	for row := range apart {
		apart[row] = make([]int, len(to)+1)
		apart[row][0] = row
	}
	for column := range apart[0] {
		apart[0][column] = column
	}

	for row := 1; row <= len(from); row++ {
		for column := 1; column <= len(to); column++ {
			replaced := apart[row-1][column-1]
			if from[row-1] != to[column-1] {
				replaced++
			}

			fewest := min(replaced, apart[row-1][column]+1, apart[row][column-1]+1)
			if swapped(from, to, row, column) {
				fewest = min(fewest, apart[row-2][column-2]+1)
			}
			apart[row][column] = fewest
		}
	}

	return apart[len(from)][len(to)]
}

// swapped reports whether the two letters before row in from are the two before column in
// to, the other way round.
func swapped(from, to string, row, column int) bool {
	if row < 2 || column < 2 {
		return false
	}

	return from[row-1] == to[column-2] && from[row-2] == to[column-1]
}
