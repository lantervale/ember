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
	"unicode"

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
	files := filesOfTheMac(t)
	texts := []string{
		"office fluffy affine flag", "AVATAR To Type fiV flY", "1/2 3/4 2024 (a) [b] --> != ...",
		"Café naïve façade fíj", "The Quick brown Thirst", "difficult", "ff\u200bi f\u200ci", "Aﬁb",
	}
	features := []string{"", "-liga", "dlig", "onum", "smcp", "c2sc,smcp", "frac", "-kern", "swsh", "aalt=1"}
	if firstRequestWins(t, hbShape) {
		features = append(features, "liga,-liga")
	}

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
			c := morxFace{hbShape: hbShape, path: path, index: index, texts: texts, script: "latn"}
			c.unplaced = kernsOtherwise(file, index)
			for _, feature := range features {
				all, byMorx := c.compare(t, f, src, feature)
				shaped, taken = shaped+all, taken+byMorx
			}
		}
	}
	t.Logf("%d faces, %d texts, %d of them by morx", faces, shaped, taken)
}

const geneva = "/System/Library/Fonts/Geneva.ttf"

// TestTheFirstRequestForAFeatureOfMorxWins is Chrome 158's and 159's, whichever hb-shape is there.
func TestTheFirstRequestForAFeatureOfMorxWins(t *testing.T) {
	file, err := os.ReadFile(geneva)
	if err != nil {
		t.Skip("no Geneva")
	}
	src, err := fontAt(file, 0)
	require.NoError(t, err)
	f := shape.ParseInstalled(src, file, 0)
	glyphs := func(features string) int {
		return len(f.Plan(shape.MakeTag("latn"), features).Shape(run(t, src, "fi")))
	}

	assert.Equal(t, 1, glyphs("liga"), "a ligature")
	assert.Equal(t, 2, glyphs("-liga"))
	assert.Equal(t, 1, glyphs("liga,-liga"))
	assert.Equal(t, 2, glyphs("-liga,liga"))
}

// firstRequestWins reports whether hbShape takes the first of two requests for a feature in a face with a morx
// table, as Chrome 159 does and HarfBuzz 14: 15 takes the last.
func firstRequestWins(t *testing.T, hbShape string) bool {
	t.Helper()
	shapedWith := func(features string) string {
		out, err := exec.Command(hbShape, "--features="+features, geneva, "fi").Output()
		require.NoError(t, err)

		return string(out)
	}

	return shapedWith("liga,-liga") == shapedWith("liga")
}

// scriptsShaped are texts of the scripts that HarfBuzz has a shaper for, which it leaves aside in a face
// with a morx table.
//
//nolint:gochecknoglobals // texts, never written
var scriptsShaped = map[string][]string{
	"thai": {
		"เขาบอกว่า", "ตั๋วไปกลับ", "ชั้นประหยัด", "น้ำ", "ป่า ฟ้า ปี่ ฝั่ง", "กุ กู ฐุ ญู ฎุ", "ที่นี่", "ก็", "ศิลป์",
		"กำ", "ค่ำ", "ผู้ใหญ่", "ฤๅษี", "๑๒๓ ๆ ฯลฯ", "ก่ก้ก๊ก๋", "่ ั", "Aก่B", "ฬึ์",
	},
	"lao":  {"ພາສາລາວ", "ກໍ່", "ນ້ຳ", "ຫຼວງ", "ທີ່", "ຂຽນ", "ປີ້ ຝຸ່ນ"},
	"hebr": {"שָׁלוֹם", "עברית", "בּ"},
	"hang": {"한국어", "각"},
	"arab": {"سلام", "لا", "اللغة العربية", "محمد", "بِسْمِ ٱللَّٰهِ", "هههه", "مستشفى", "كتاب جميل"},
	// the last two hold a letter that comes ready made, and is taken apart
	"tibt": {"བོད་སྐད", "ཀྲ", "\u0f64\u0f81", "\u0f40\u0f73"},
	"khmr": {"ខ្មែរ"},
	"deva": {"हिन्दी", "क्ष"},
	"mymr": {"မြန်မာ", "ကျေးဇူး", "နိုင်ငံ"},
	"mlym": {"മലയാളം", "ക്ഷേമം", "സ്വാതന്ത്ര്യം"},
	"sinh": {"සිංහල", "ශ්\u200dරී", "ක්\u200dරමය"},
	"beng": {"বাংলা", "ক্ষুদ্র", "রাষ্ট্র"},
	"gujr": {"ગુજરાતી", "ક્ષેત્ર"},
	"guru": {"ਪੰਜਾਬੀ", "ਪ੍ਰੇਮ"},
	"knda": {"ಕನ್ನಡ", "ಕ್ಷೇತ್ರ"},
	"orya": {"ଓଡ଼ିଆ", "କ୍ଷେତ୍ର"},
	"taml": {"தமிழ்", "கொடு"},
	"telu": {"తెలుగు", "క్షేమం"},
}

// TestTheMachinesMorxShapesTheScriptsOfAShaperAsHarfBuzzShapesThem compares them, where hb-shape is, in
// every face of the Mac whose morx ember takes them by.
func TestTheMachinesMorxShapesTheScriptsOfAShaperAsHarfBuzzShapesThem(t *testing.T) {
	hbShape, err := exec.LookPath("hb-shape")
	if err != nil {
		t.Skip("no hb-shape")
	}

	taken := map[string]int{}
	for _, path := range filesOfTheMac(t) {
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
			for script, texts := range scriptsShaped {
				c := morxFace{hbShape: hbShape, path: path, index: index, texts: texts, script: script}
				c.unplaced = kernsOtherwise(file, index)
				_, byMorx := c.compare(t, f, src, "")
				taken[script] += byMorx
			}
		}
	}
	t.Logf("texts by morx: %v", taken)
}

// TestAThaiMarkInThonburiIsNoGlyphOfItsOwn shapes Thai in the font that a Mac draws it with, whose glyph
// for a mark alone has a dotted circle under it.
func TestAThaiMarkInThonburiIsNoGlyphOfItsOwn(t *testing.T) {
	file, err := os.ReadFile("/System/Library/Fonts/Supplemental/Thonburi.ttc")
	if err != nil {
		t.Skip("no Thonburi")
	}
	src, err := fontAt(file, 0)
	require.NoError(t, err)
	plan := shape.ParseInstalled(src, file, 0).Plan(shape.MakeTag("thai"), "")

	for _, text := range []string{"ว่า", "ตั๋ว", "กลับ", "ชั้น", "น้ำ", "ผู้"} {
		letters := run(t, src, text)
		alone := map[uint16]bool{}
		for _, g := range letters {
			if unicode.Is(unicode.Mn, g.Char) {
				alone[g.ID] = true
			}
		}

		for _, g := range plan.Shape(letters) {
			assert.False(t, alone[g.ID], "%q has the glyph of a mark alone", text)
		}
	}
}

func filesOfTheMac(t *testing.T) []string {
	t.Helper()
	var files []string
	for _, folder := range []string{"/System/Library/Fonts", "/System/Library/Fonts/Supplemental"} {
		for _, kind := range []string{"*.ttf", "*.ttc", "*.otf"} {
			found, err := filepath.Glob(folder + "/" + kind)
			require.NoError(t, err)
			files = append(files, found...)
		}
	}
	if len(files) == 0 {
		t.Skip("the fonts are the Mac's")
	}

	return files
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
	// script is that of the texts.
	script string
	// unplaced is whether the face is kerned by what is not read (kernsOtherwise): its glyphs alone
	// are compared, not their places.
	unplaced bool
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
	p := f.Plan(shape.MakeTag(c.script), feature)
	if !p.TakesMorx() || len(asked) == 0 {
		return len(asked), 0
	}

	cmd := exec.Command(c.hbShape, "--no-glyph-names", "--face-index="+strconv.Itoa(c.index),
		"--font-size="+strconv.Itoa(int(src.UnitsPerEm())), "--features="+feature, "--script="+c.script, c.path)
	cmd.Stdin = strings.NewReader(strings.Join(asked, "\n") + "\n")
	out, err := cmd.Output()
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	require.Len(t, lines, len(asked))

	// two that are looked up in the Mac's own cmap, not Unicode's
	oldFigures := filepath.Base(c.path) == "Didot.ttc" && feature == "onum"
	accents := filepath.Base(c.path) == "Zapfino.ttf"
	for i, line := range lines {
		where := []any{"%q with %q in %s, %d", asked[i], feature, filepath.Base(c.path), c.index}
		want := strings.ReplaceAll(strings.ReplaceAll(line, "|", "|gid"), "[", "[gid")
		got := p.Shape(glyphs[i])
		shaped := hb(got, p.RightToLeft())
		switch {
		case oldFigures && strings.Contains(asked[i], "2024"), accents && strings.Contains(asked[i], "é"):
		case c.unplaced:
			assert.Equal(t, glyphsOf(want), glyphsOf(shaped), where...)
		default:
			assert.Equal(t, want, shaped, where...)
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

// kernsOtherwise reports whether the index-th font of file is kerned by a table that is not read: a
// kerx, or a subtable of Apple's kern that is no list of pairs.
func kernsOtherwise(file []byte, index int) bool {
	kern, has := tablesOf(file, index)["kern"]
	if _, extended := tablesOf(file, index)["kerx"]; extended || !has {
		return extended
	}
	const appleVersion, header = 0x00010000, 8
	if binary.BigEndian.Uint32(kern) != appleVersion {
		return false
	}

	at := header
	for range binary.BigEndian.Uint32(kern[4:]) {
		if format := kern[at+5]; format != 0 {
			return true
		}
		at += int(binary.BigEndian.Uint32(kern[at:]))
	}

	return false
}

// tablesOf are the tables of the index-th font of file, by their names.
func tablesOf(file []byte, index int) map[string][]byte {
	at := 0
	if collectionSize(file) > 0 {
		at = int(binary.BigEndian.Uint32(file[12+4*index:]))
	}
	tables := map[string][]byte{}
	for i := range int(binary.BigEndian.Uint16(file[at+4:])) {
		record := file[at+12+16*i:]
		from, size := binary.BigEndian.Uint32(record[8:]), binary.BigEndian.Uint32(record[12:])
		tables[string(record[:4])] = file[from : from+size]
	}

	return tables
}
