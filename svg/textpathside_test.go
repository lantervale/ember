package svg //nolint:testpackage // white-box: draws through the package's own test helper

import (
	"fmt"
	"image"
	"testing"
)

// inkBox is the box of the pixels drawn in img, and whether any is.
func inkBox(img *image.RGBA) (image.Rectangle, bool) {
	box := image.Rectangle{}
	found := false
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			if img.RGBAAt(x, y).A == 0 {
				continue
			}
			pixel := image.Rect(x, y, x+1, y+1)
			if found {
				box = box.Union(pixel)
			} else {
				box, found = pixel, true
			}
		}
	}
	return box, found
}

func textOnPath(t *testing.T, attrs string) image.Rectangle {
	t.Helper()
	img := draw(t, fmt.Sprintf(`<path id="p" d="M10 50 H90"/>
		<text font-size="10" fill="blue"><textPath href="#p" %s>ll</textPath></text>`, attrs))
	box, found := inkBox(img)
	if !found {
		t.Fatalf("nothing set along the path with %s", attrs)
	}
	return box
}

func TestATextOnTheRightSideOfAPathRunsItBackwardsHangingUnderIt(t *testing.T) {
	left := textOnPath(t, ``)
	if left.Min.X < 9 || left.Max.X > 20 || left.Max.Y > 51 {
		t.Errorf("on the left side the text starts at the path's start and stands over it: ink in %v", left)
	}

	right := textOnPath(t, `side="right"`)
	if right.Max.X > 91 || right.Min.X < 80 || right.Min.Y < 49 {
		t.Errorf("on the right side the text starts at the path's end, runs back and hangs under it: ink in %v", right)
	}
	if right.Dx() != left.Dx() || right.Dy() != left.Dy() {
		t.Errorf("the same glyphs either side: %v on the left, %v on the right", left, right)
	}
}

func TestAStartOffsetOnTheRightSideIsMeasuredFromThePathsEnd(t *testing.T) {
	box := textOnPath(t, `side="right" startOffset="50%"`)
	if box.Max.X > 51 || box.Min.X < 40 || box.Min.Y < 49 {
		t.Errorf("half way along from the end is the middle, the text running back from it: ink in %v", box)
	}
}

func TestAnotherSideThanRightIsTheLeft(t *testing.T) {
	left := textOnPath(t, ``)
	for _, side := range []string{`side="left"`, `side="Right"`, `side=" right "`, `side="bottom"`} {
		if got := textOnPath(t, side); got != left {
			t.Errorf("%s: ink in %v, want the left side's %v", side, got, left)
		}
	}
}
