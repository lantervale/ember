package reftest

import "testing"

func TestPagesAreDrawnInEmbersFacesUnlessAskedForAMacs(t *testing.T) {
	t.Setenv(facesOf, "")
	if opts := faces(); len(opts) != 0 {
		t.Errorf("no faces named: %d options, want none", len(opts))
	}

	t.Setenv(facesOf, "mac")
	if opts := faces(); len(opts) != 2 {
		t.Errorf("a Mac's: %d options, want its fonts and its generic families", len(opts))
	}
}
