package svg //nolint:testpackage // white-box: reads the parsed model's unexported parts

import (
	"image/color"
	"testing"
)

func TestTheRootsBackgroundIsPaintedUnderThePicture(t *testing.T) {
	p, err := NewPicture([]byte(`<svg ` + xmlns + ` width="100" height="100" style="background: black">
		<rect x="20" y="20" width="40" height="40" fill="red" fill-opacity="0.75"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	img, err := p.Rasterise(100, 100)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, img, "the background where nothing is drawn", 5, 5, color.RGBA{0, 0, 0, 255}, 0)
	expect(t, img, "the rect over it", 30, 30, color.RGBA{191, 0, 0, 255}, 1)
}

func TestARootWithoutABackgroundStaysClear(t *testing.T) {
	img := draw(t, `<rect x="20" y="20" width="40" height="40" fill="red"/>`)
	expect(t, img, "clear round the rect", 5, 5, color.RGBA{}, 0)
}

func TestTheRootsBackgroundColorPropertyCountsToo(t *testing.T) {
	p, err := NewPicture([]byte(`<svg ` + xmlns + ` width="10" height="10" style="background-color: lime"/>`))
	if err != nil {
		t.Fatal(err)
	}
	img, err := p.Rasterise(10, 10)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, img, "lime", 5, 5, color.RGBA{0, 255, 0, 255}, 0)
}
