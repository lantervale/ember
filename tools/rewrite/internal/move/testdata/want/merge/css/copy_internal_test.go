package css

import "testing"

func TestACopyHasNoSpaces(t *testing.T) {
	if copiedBlockOf(" a ") != "a" {
		t.Fail()
	}
}
