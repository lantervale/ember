package platform //nolint:testpackage // shares window_test's package

import "testing"

func TestAKeepAwakeHoldsUntilLetGo(t *testing.T) {
	awake := NewKeepAwake("Playing with a gamepad")

	if !awake.Held() || awake.Reason() != "Playing with a gamepad" {
		t.Fatalf("made held, with its reason: %v %q", awake.Held(), awake.Reason())
	}

	awake.SetHeld(false)
	if awake.Held() {
		t.Fatal("let go")
	}

	awake.SetHeld(true)
	if !awake.Held() {
		t.Fatal("held again")
	}
}
