package uses

import (
	"strings"
	"testing" // the last of its group
)

func TestABlockOfTheLibraryAlone(t *testing.T) {
	var s screen
	s.value.AddSheet("p {}")

	t.Log(strings.ToUpper("done"))
}
