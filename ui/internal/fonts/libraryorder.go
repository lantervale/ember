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

	mu         sync.Mutex
	byLanguage map[string]*languageOrder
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
	behind map[fallbackClass][]listedFace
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

// in is the order for lang, done false while the library is asked.
func (o *libraryOrder) in(lang string) (*languageOrder, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	order := o.byLanguage[lang]
	if order == nil {
		order = &languageOrder{done: make(chan struct{})}
		o.byLanguage[lang] = order
		go o.sort(lang, order)
	}

	select {
	case <-order.done:
		return order, true
	default:
		return nil, false
	}
}

func (o *libraryOrder) sort(lang string, order *languageOrder) {
	defer close(order.done)
	order.behind = map[fallbackClass][]listedFace{}
	for class, families := range linuxGenerics(lang) {
		for _, family := range families {
			if font, ok := o.library.match(family, lang); ok {
				order.behind[class] = o.add(order.behind[class], font)
			}
		}
	}
	for _, font := range o.library.sorted(lang) {
		order.faces = o.add(order.faces, font)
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

// linuxGenerics are the families that Chrome on Linux tries for a text of each class before it asks the library for
// a letter, in lang: by the generic one, and then its standard font. The library says which font of the machine each
// is.
func linuxGenerics(lang string) map[fallbackClass][]string {
	written, known := windowsLocale(lang)
	if !known {
		written = localeOf(lang)
	}
	switch written {
	case localeJa, localeKo, localeZhHans, localeZhHant, localeUrdu, localeDevanagari:
		return map[fallbackClass][]string{
			classSans:  {genericSans},
			classSerif: {genericSerif},
			classMono:  {genericMono},
		}
	case localeNone, localeArabic, localeCyrillic:
	}

	return map[fallbackClass][]string{
		classSans:       {arial, timesNewRoman},
		classSerif:      {timesNewRoman},
		classMono:       {genericMono, timesNewRoman},
		classNamedAlone: {timesNewRoman},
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

// settled reports whether the library has answered for every language asked.
func (o *libraryOrder) settled() bool {
	for _, order := range o.begun() {
		select {
		case <-order.done:
		default:
			return false
		}
	}

	return true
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
	if c := s.firstSorted(order.behind[cx.class], r, cx); c != nil {
		return c
	}
	if written, _ := windowsLocale(cx.lang); written == localeUrdu && unicode.Is(unicode.Arabic, r) {
		if c := s.firstWith(r, cx, slices.Values([]string{"Noto Nastaliq Urdu"})); c != nil {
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
