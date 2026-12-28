package css

import (
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// A cache counts what a sheet says it weighs: it must stay near what the sheet takes.
func TestASheetWeighsAboutWhatItTakesInMemory(t *testing.T) { //nolint:paralleltest // it reads the heap
	for name, rule := range map[string]string{
		"plain declarations":   ".a%d .b:hover { color: red; margin: 1px 2px; width: 10px }\n",
		"custom properties":    ".a%d { --size: 10px; width: var(--size); color: rgb(1 2 3 / 50%%) }\n",
		"lists of selectors":   ".a%d, .b > .c, [data-x=y] em { display: none }\n",
		"rules in media rules": "@media (width > 10px) { .a%d { color: red } }\n",
	} {
		t.Run(name, func(t *testing.T) { //nolint:paralleltest // it reads the heap
			var text strings.Builder
			for i := range 3000 {
				fmt.Fprintf(&text, rule, i)
			}

			before := liveHeap()
			sheet, _ := Parse("t.css", strings.Clone(text.String()), Browser())
			taken := float64(liveHeap() - before)
			weight := float64(sheet.Weight())
			runtime.KeepAlive(sheet)

			assert.Greater(t, weight, 0.7*taken)
			assert.Less(t, weight, 1.6*taken)
		})
	}
}

func liveHeap() uint64 {
	runtime.GC()
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)

	return stats.HeapAlloc
}
