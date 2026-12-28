package shape_test

import (
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/fontfile"
	"github.com/lantervale/ember/internal/shape"
)

// TestTheMachinesMorxShapesAsHarfBuzzShapesIt compares, where hb-shape is, the shaping of
// ordinary texts in every face of the Mac that has a morx table, with features on and off.
func TestTheMachinesMorxShapesAsHarfBuzzShapesIt(t *testing.T) {
	hbShape, err := exec.LookPath("hb-shape")
	if err != nil {
		t.Skip("no hb-shape")
	}
	var files []string
	for _, folder := range []string{"/System/Library/Fonts", "/System/Library/Fonts/Supplemental"} {
		for _, kind := range []string{"*.ttf", "*.ttc", "*.otf"} {
			found, globErr := filepath.Glob(folder + "/" + kind)
			require.NoError(t, globErr)
			files = append(files, found...)
		}
	}
	texts := []string{
		"office fluffy affine flag", "AVATAR To Type fiV flY", "1/2 3/4 2024 (a) [b] --> != ...",
		"Café naïve façade fíj", "The Quick brown Thirst", "difficult", "ff\u200bi f\u200ci", "Aﬁb",
	}
	features := []string{"", "-liga", "dlig", "onum", "smcp", "c2sc,smcp", "frac", "-kern", "liga,-liga", "swsh", "aalt=1"}

	shaped, taken, faces := 0, 0, 0
	for _, path := range files {
		file, readErr := os.ReadFile(path)
		require.NoError(t, readErr)
		for index := range max(collectionSize(file), 1) {
			src, parseErr := fontAt(file, index)
			if parseErr != nil {
				continue
			}
			f := shape.ParseInstalled(src, file, index)
			if !f.HasMorx() {
				continue
			}
			faces++
			c := morxFace{hbShape: hbShape, path: path, index: index, texts: texts}
			c.kerx = slices.Contains(tagsOf(file, index), "kerx")
			for _, feature := range features {
				all, byMorx := c.compare(t, f, src, feature)
				shaped, taken = shaped+all, taken+byMorx
			}
		}
	}
	t.Logf("%d faces, %d texts, %d of them by morx", faces, shaped, taken)
}

// collectionSize is how many fonts file, a collection, holds, 0 for the file of one.
func collectionSize(file []byte) int {
	if string(file[:4]) != "ttcf" {
		return 0
	}

	return int(binary.BigEndian.Uint32(file[8:]))
}

func ids(glyphs []shape.Glyph) []uint16 {
	out := make([]uint16, len(glyphs))
	for i, g := range glyphs {
		out[i] = g.ID
	}

	return out
}

// morxFace is a face of the machine compared, by its file and its place there.
type morxFace struct {
	hbShape, path string
	index         int
	texts         []string
	// kerx is whether the face has a kerx table, which is not read: its glyphs alone are
	// compared, not their places.
	kerx bool
}

// compare holds the shaping of the texts the face has the glyphs of to hb-shape's, and
// counts them, and those shaped by its morx.
func (c *morxFace) compare(t *testing.T, f *shape.Font, src *fontfile.Font, feature string) (int, int) {
	t.Helper()
	var glyphs [][]shape.Glyph
	var asked []string
	for _, text := range c.texts {
		g := run(t, src, text)
		if !slices.Contains(ids(g), 0) {
			glyphs, asked = append(glyphs, g), append(asked, text)
		}
	}
	p := f.Plan(shape.MakeTag("latn"), feature)
	if !p.TakesMorx() || len(asked) == 0 {
		return len(asked), 0
	}

	cmd := exec.Command(c.hbShape, "--no-glyph-names", "--face-index="+strconv.Itoa(c.index),
		"--font-size="+strconv.Itoa(int(src.UnitsPerEm())), "--features="+feature, "--script=latn",
		"--direction=ltr", c.path)
	cmd.Stdin = strings.NewReader(strings.Join(asked, "\n") + "\n")
	out, err := cmd.Output()
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	require.Len(t, lines, len(asked))

	// Didot's figures are looked up in the Mac's own cmap, not Unicode's
	oldFigures := filepath.Base(c.path) == "Didot.ttc" && feature == "onum"
	for i, line := range lines {
		where := []any{"%q with %q in %s, %d", asked[i], feature, filepath.Base(c.path), c.index}
		want := strings.ReplaceAll(strings.ReplaceAll(line, "|", "|gid"), "[", "[gid")
		got := p.Shape(glyphs[i])
		switch {
		case oldFigures && strings.Contains(asked[i], "2024"):
		case c.kerx:
			assert.Equal(t, glyphsOf(want), glyphsOf(hb(got)), where...)
		default:
			assert.Equal(t, want, hb(got), where...)
		}
		hides := strings.ContainsAny(asked[i], "\u200b\u200c")
		if !hides && !slices.Equal(ids(got), ids(glyphs[i])) {
			assert.True(t, p.Touches(glyphs[i]), where...)
		}
	}

	return len(asked), len(asked)
}

// glyphsOf is shaped, as hb-shape writes it, without its places and advances.
func glyphsOf(shaped string) []string {
	parts := strings.Split(shaped, "|")
	for i, part := range parts {
		parts[i], _, _ = strings.Cut(part, "=")
	}

	return parts
}

// tagsOf are the names of the tables of the index-th font of file.
func tagsOf(file []byte, index int) []string {
	at := 0
	if collectionSize(file) > 0 {
		at = int(binary.BigEndian.Uint32(file[12+4*index:]))
	}
	tags := make([]string, binary.BigEndian.Uint16(file[at+4:]))
	for i := range tags {
		record := at + 12 + 16*i
		tags[i] = string(file[record : record+4])
	}

	return tags
}
