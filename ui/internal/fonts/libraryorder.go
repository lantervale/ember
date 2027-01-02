package fonts

import (
	"runtime"
	"slices"
	"sync"
	"unicode"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/fontconfig"
)

// libraryOrder is the machine's fonts in the order its font library has them for each language, as Chrome on Linux
// asks it: once for a language, off the frame.
type libraryOrder struct {
	library fontLibrary
	files   map[fontconfig.Font]listedFace
	family  func(name string) *installedFamily
	// coverage begins reading the cmaps of the machine's families, where nothing has yet, and is closed once
	// they are read.
	coverage func() chan struct{}

	mu         sync.Mutex
	byLanguage map[string]*languageOrder
	// queue are the languages the library is still to be asked for, one after the other, and asking is
	// whether it is being asked.
	queue  []string
	asking bool
}

// fontLibrary is what is asked of the system's font library.
type fontLibrary struct {
	sorted func(lang string) []fontconfig.Font
	match  func(family, lang string) (fontconfig.Font, bool)
}

// listedFace is an installed face and its family.
type listedFace struct {
	family *installedFamily
	face   *installedFace
}

// languageOrder is the faces for a language, once done is closed: those behind the font list of a text of each
// class, and then faces, all that the library sorts.
type languageOrder struct {
	done   chan struct{}
	behind perClass[[]listedFace]
	faces  []listedFace
}

// orderedBy has idx, made of found, draw what no font of a text has in the order library gives.
func (idx *Installed) orderedBy(library fontLibrary, found []scanned) {
	files := make(map[fontconfig.Font]listedFace, len(found))
	for i := range found {
		face := &found[i].installedFace
		files[fontconfig.Font{Path: face.path, Index: face.index}] = listedFace{idx.family(found[i].family), face}
	}
	idx.order = &libraryOrder{
		library:    library,
		files:      files,
		family:     idx.family,
		coverage:   idx.coverage,
		byLanguage: map[string]*languageOrder{},
	}
}

// languageOf is the language of f where the library sorts by it, "" on a machine without one.
func (idx *Installed) languageOf(f computed.Font) string {
	if idx == nil || idx.order == nil {
		return ""
	}

	return f.Lang
}

// in is the order for lang, complete once its done is closed.
func (o *libraryOrder) in(lang string) *languageOrder {
	o.mu.Lock()
	defer o.mu.Unlock()
	if order := o.byLanguage[lang]; order != nil {
		return order
	}

	order := &languageOrder{done: make(chan struct{})}
	o.byLanguage[lang] = order
	o.queue = append(o.queue, lang)
	if !o.asking {
		o.asking = true
		go o.ask()
	}

	return order
}

// ask asks the library for the languages of the queue in turn, until there is none: each call holds a thread, and
// a page may be in hundreds of languages.
func (o *libraryOrder) ask() {
	<-o.coverage()
	for {
		o.mu.Lock()
		if len(o.queue) == 0 {
			o.asking = false
			o.mu.Unlock()

			return
		}
		lang := o.queue[0]
		o.queue = o.queue[1:]
		order := o.byLanguage[lang]
		o.mu.Unlock()

		o.sort(lang, order)
		close(order.done)
	}
}

func (o *libraryOrder) sort(lang string, order *languageOrder) {
	generics := linuxGenerics(lang)
	order.behind = perClass[[]listedFace]{
		sans:  o.fontsFor(generics.sans),
		serif: o.fontsFor(generics.serif),
		mono:  o.fontsFor(generics.mono),
		alone: o.fontsFor(generics.alone),
	}
	for _, font := range o.library.sorted(lang) {
		order.faces = o.add(order.faces, font)
	}
	for _, listed := range order.faces {
		// read here and not in a frame: its family may have left it out, and then nothing has read it
		listed.face.coverage()
	}
}

// add is faces with font behind them, where the machine's index has it.
func (o *libraryOrder) add(faces []listedFace, font fontconfig.Font) []listedFace {
	listed, ok := o.files[font]
	if !ok || listed.family == nil {
		return faces
	}

	return append(faces, listed)
}

// fontsFor are the fonts for families, each with what it takes where the machine lacks it.
func (o *libraryOrder) fontsFor(families [][]string) []listedFace {
	var fonts []listedFace
	for _, alternatives := range families {
		if font, ok := o.firstOf(alternatives); ok {
			fonts = append(fonts, font)
		}
	}

	return fonts
}

// firstOf is the font for the first of alternatives there is one for: a family that the machine has, or the last
// of them, for which the library has one of another name.
func (o *libraryOrder) firstOf(alternatives []string) (listedFace, bool) {
	last := len(alternatives) - 1
	for _, name := range alternatives[:last] {
		if family := o.family(name); family != nil {
			return listedFace{family, closestFace(family.faces, 400, false)}, true
		}
	}
	font, ok := o.library.match(alternatives[last], "")
	if !ok {
		return listedFace{}, false
	}
	listed, ok := o.files[font]

	return listed, ok && listed.family != nil
}

// perClass is something for a text of each class there is where the generic family of a font list says it
// (classesByGeneric).
type perClass[T any] struct{ sans, serif, mono, alone T }

func (p perClass[T]) of(class fallbackClass) T {
	switch class {
	case classSans:
		return p.sans
	case classSerif:
		return p.serif
	case classMono:
		return p.mono
	case classNamedAlone, classNamedSerif, classNamedSerifBeforeSerif, classSansBeforeSerif:
	}

	return p.alone
}

// linuxGenerics are the families that Chrome on Linux tries for a text of each class before it asks the library for
// a letter, in lang, each with what it takes where the machine lacks it: the generic one of the class, and then its
// standard font. It asks for them in no language.
func linuxGenerics(lang string) perClass[[][]string] {
	written, known := windowsLocale(lang)
	if !known {
		written = localeOf(lang)
	}
	switch written {
	case localeJa:
		generics := notoCJK("JP")
		generics.mono[0] = []string{"Noto Sans Mono CJK JP", genericMono}

		return generics
	case localeKo:
		return notoCJK("KR")
	case localeZhHans:
		return notoCJK("SC")
	case localeZhHant:
		return notoCJK("TC")
	case localeUrdu:
		return perClass[[][]string]{
			sans:  [][]string{{nastaliq, genericSans}},
			serif: [][]string{{nastaliq, genericSerif}},
			mono:  [][]string{{genericMono}},
		}
	case localeDevanagari:
		return perClass[[][]string]{
			sans:  [][]string{{"Noto Sans Devanagari", genericSans}},
			serif: [][]string{{"Noto Serif Devanagari", genericSerif}},
			mono:  [][]string{{"Noto Sans Mono", genericMono}, {"Noto Sans Devanagari", genericSans}},
		}
	case localeNone, localeArabic, localeCyrillic:
	}

	return perClass[[][]string]{
		sans:  [][]string{{arial}, {timesNewRoman}},
		serif: [][]string{{timesNewRoman}},
		mono:  [][]string{{genericMono}, {timesNewRoman}},
		alone: [][]string{{timesNewRoman}},
	}
}

// nastaliq is Noto's font for the hand that Urdu is written in.
const nastaliq = "Noto Nastaliq Urdu"

// notoCJK are the families for a language of Chinese, Japanese and Korean, by what Noto calls it.
func notoCJK(language string) perClass[[][]string] {
	standard := []string{"Noto Sans CJK " + language, timesNewRoman}

	return perClass[[][]string]{
		sans:  [][]string{{"Noto Sans CJK " + language, arial}, standard},
		serif: [][]string{{"Noto Serif CJK " + language, timesNewRoman}, standard},
		mono:  [][]string{{genericMono}, standard},
		alone: [][]string{standard},
	}
}

// begun are the languages asked for so far.
func (o *libraryOrder) begun() []*languageOrder {
	if o == nil {
		return nil
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	orders := make([]*languageOrder, 0, len(o.byLanguage))
	for _, order := range o.byLanguage {
		orders = append(orders, order)
	}

	return orders
}

// await waits for the library to answer for every language asked.
func (o *libraryOrder) await() {
	for _, order := range o.begun() {
		<-order.done
	}
}

// inLibrarysOrder is the face of order that draws r in cx: one behind the font list of the text, then the font
// of Urdu's own hand where the text is in it, which the library may not know it by, then the first the library sorts.
func (s *Set) inLibrarysOrder(order *languageOrder, r rune, cx fallbackContext) *Face {
	if c := s.firstSorted(order.behind.of(cx.class), r, cx); c != nil {
		return c
	}
	if written, _ := windowsLocale(cx.lang); written == localeUrdu && unicode.Is(unicode.Arabic, r) {
		if c := s.firstWith(r, cx, slices.Values([]string{nastaliq})); c != nil {
			return c
		}
	}

	return s.firstSorted(order.faces, r, cx)
}

// firstSorted is the first of sorted that has r, in the weight and the style of cx that its family has.
func (s *Set) firstSorted(sorted []listedFace, r rune, cx fallbackContext) *Face {
	for _, listed := range sorted {
		if cx.bold || cx.italic {
			styled := closestFace(listed.family.faces, cx.weight(), cx.italic)
			if c := s.outlineFace(listed.family, styled, r); c != nil {
				return c
			}
		}
		if c := s.outlineFace(listed.family, listed.face, r); c != nil {
			return c
		}
	}

	return nil
}

// sortsByLanguage is whether the system may have such a library.
const sortsByLanguage = runtime.GOOS == goosLinux

// goosLinux is Linux's GOOS.
const goosLinux = "linux"

// sortedLanguage is the language that picks the machine's faces for f where the library sorts them, "" elsewhere.
func sortedLanguage(f computed.Font) string {
	if !sortsByLanguage {
		return ""
	}

	return f.Lang
}
