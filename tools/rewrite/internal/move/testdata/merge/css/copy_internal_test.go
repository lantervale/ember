package css

import "testing"

func TestACopyHasNoSpaces(t *testing.T) {
	if blockOf(" a ") != "a" {
		t.Fail()
	}
}
