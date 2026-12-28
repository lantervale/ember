package uses

import (
	"testing"

	"github.com/lantervale/ember/css"
)

func TestOneImportOfTheLibraryAlone(t *testing.T) {
	var s screen
	css.AddSheet(&s.value, "p {}")
}
