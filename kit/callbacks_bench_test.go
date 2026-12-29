package kit_test

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
)

const pressedRows = 10_000

// rowsToPress is a table of rows, each of which hears a click where press is given.
func rowsToPress(press func()) *ui.Node {
	body := html.Tbody()
	for i := range pressedRows {
		row := html.Tr(
			html.Td(ui.Text(fmt.Sprint("Save ", i))),
			html.Td(ui.Text("12 h")),
		)
		if press != nil {
			ui.Press().Apply(row)
			ui.OnClick(press).Apply(row)
		}
		body.Append(row)
	}

	return html.Table(body)
}

// BenchmarkAClickInATableOfRowsThatHearOne is a press and a release on a row, and the frames
// that carry the click up to its callback.
func BenchmarkAClickInATableOfRowsThatHearOne(b *testing.B) {
	clicked := 0
	table := rowsToPress(func() { clicked++ })
	f := frame(table)
	row := table.Children()[0].Children()[5]
	in := f.win.Input()
	in.SetMouse(f.doc.BorderBox(row).Center())
	f.w.RunFrames(3)

	b.ResetTimer()
	for range b.N {
		in.SetMouseButton(input.MouseLeft, true)
		f.w.RunFrames(1)
		in.SetMouseButton(input.MouseLeft, false)
		f.w.RunFrames(1)
	}
	b.StopTimer()
	f.w.RunFrames(2) // the last click is told
	if clicked < b.N {
		b.Fatalf("%d clicks heard of %d", clicked, b.N)
	}
}

// BenchmarkMakingATableOfRowsThatHearAClick gives the bytes each row holds, with a callback on
// it and without.
func BenchmarkMakingATableOfRowsThatHearAClick(b *testing.B) {
	for _, c := range []struct {
		name  string
		press func()
	}{{"a callback on each", func() {}}, {"none", nil}} {
		b.Run(c.name, func(b *testing.B) {
			var held uint64
			for range b.N {
				before := heapNow()
				table := rowsToPress(c.press)
				held = heapNow() - before
				runtime.KeepAlive(table)
			}
			b.ReportMetric(float64(held)/pressedRows, "B-held/row")
		})
	}
}

func heapNow() uint64 {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return m.HeapAlloc
}
