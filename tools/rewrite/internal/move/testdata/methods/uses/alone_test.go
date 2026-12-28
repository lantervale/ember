package uses

import "testing"

func TestOneImportOfTheLibraryAlone(t *testing.T) {
	var s screen
	s.value.AddSheet("p {}")
}
