package shape //nolint:testpackage // benchmarks the shaping under the caches of text

import (
	"os"
	"strings"
	"testing"

	"golang.org/x/image/font/sfnt"

	"github.com/lantervale/ember/internal/fontfile"
)

// BenchmarkShapeInTheMacsFonts shapes the words of a sentence, none of them kept, in the faces
// a browser on a Mac draws a page with that names none, by their old kern table alone and with
// their morx.
func BenchmarkShapeInTheMacsFonts(b *testing.B) {
	words := strings.Fields("the war began in Europe when the first five officers found that Germany had invaded " +
		"Poland, and the allies declared war; the article tells of the years that followed")
	for _, name := range []string{"Times", "Helvetica"} {
		file, err := os.ReadFile("/System/Library/Fonts/" + name + ".ttc")
		if err != nil {
			b.Skip("not a Mac")
		}
		collection, err := sfnt.ParseCollection(file)
		if err != nil {
			b.Fatal(err)
		}
		face, err := collection.Font(0)
		if err != nil {
			b.Fatal(err)
		}
		src := &fontfile.Font{Font: face}

		for how, f := range map[string]*Font{"kern": ParseFont(src, file, 0), "morx": ParseInstalled(src, file, 0)} {
			b.Run(name+"/"+how, func(b *testing.B) {
				p := f.Plan(MakeTag("latn"), "")
				var runs [][]Glyph
				for _, word := range words {
					var run []Glyph
					for i, r := range word {
						run = append(run, Glyph{ID: f.nominal(r), Char: r, Cluster: int32(i)}) //nolint:gosec // a word
					}
					runs = append(runs, run)
				}
				scratch := make([]Glyph, 64)

				b.ReportAllocs()
				for b.Loop() {
					for _, run := range runs {
						p.ShapeIn(scratch[:copy(scratch, run)], "", "")
					}
				}
			})
		}
	}
}
