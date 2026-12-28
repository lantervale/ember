package css

import "testing"

func TestABlockIsItsText(t *testing.T) {
	if blockOf("a") != "a" {
		t.Fail()
	}
}
