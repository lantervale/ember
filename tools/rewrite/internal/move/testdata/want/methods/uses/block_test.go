package uses

import (
	"strings"
	"testing" // the last of its group

	"github.com/lantervale/ember/css"
)

func TestABlockOfTheLibraryAlone(t *testing.T) {
	var s screen
	css.AddSheet(&s.value, "p {}")

	t.Log(strings.ToUpper("done"))
}
