package ui

import "testing"

func TestInside(t *testing.T) {
	if Div() == nil {
		t.Fatal("no element")
	}
}
