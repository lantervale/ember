package main

import (
	"strings"

	"github.com/lantervale/ember/tools/cssmap/internal/cut"
)

// The homes of decision 0299 that take something from ui/css.
const (
	language  cut.Home = "css"
	markup    cut.Home = "html"
	engine    cut.Home = "ui/internal"
	typed     cut.Home = "ui/style"
	selectors cut.Home = "ui/selector"
	medium    cut.Home = "ui/media"
	fonts     cut.Home = "ui/font"
)

// marks tell the language from the engine in ui/css.
func marks() cut.Marks {
	return cut.Marks{
		Tokens: []string{"Token", "Component"},
		Engine: []string{"Computed", "Node", "ctx", "measures", "restyler", "Transitions"},
	}
}

// plan is decision 0299 as a table: a file is listed under the home of
// most of it, and what names a token goes to the language from any file.
func plan() *cut.Plan {
	p := &cut.Plan{
		Homes:    []cut.Home{language, engine, typed, selectors, medium, fonts, markup},
		Files:    map[string]cut.Home{},
		Decls:    map[string]cut.Home{},
		Language: language,
		Imports: map[cut.Home][]cut.Home{
			language:  {typed, selectors, medium, fonts},
			markup:    {typed},
			typed:     {selectors, medium, engine},
			selectors: {engine},
			medium:    {engine},
			fonts:     {engine},
		},
		Outside: []cut.Home{language, markup},
	}

	for home, names := range filesOf() {
		for name := range strings.FieldsSeq(names) {
			p.Files[name+".go"] = home
		}
	}
	for home, names := range declsOf() {
		for name := range strings.FieldsSeq(names) {
			p.Decls[name] = home
		}
	}

	return p
}

func filesOf() map[cut.Home]string {
	return map[cut.Home]string{
		// Tokens, parser, readers, and the values written back as text.
		language: `
			align anchor anchorarea anchormoving anchorprops anplusb aspectratio
			backgroundposition baselines borderimage bordershape boxshadow
			calcsize calcsizemoving clip clipmargin clipmask clippath clipref
			colorlayers colors colourread columnwrap computedmath containintrinsic
			containment content contentvisibility contrastcolor cornershape
			cornershorthands counterlonghand crossfade cssom cursor
			declared decode decoration deferredcolour discretemoving
			emphasis expand fadesource families features filtertext flexmoving
			flexwrap fontmoving fontshorthand fontsizeadjust fontstretch
			fontstyle fontsynthesis fontvariations fontweight function
			gapmoving gaprules gradient gradientmethod grammar gridareas
			gridlanes hyphenation imagefunction import individualtransforms
			initialletter inspect interactivity join justification keywords
			legacygradient maskborder math motion moving movingborders
			movingcolours movingimages movingoutline named nesting
			objectviewbox opticalsizing origins overlay palettemix parse
			pseudo radius random readelement readfilter readlength readoffsets readshadow readshape
			readshapecommands readtracks readtransform relativespecified ruleinsets
			rulelists scheme selector shapeoutside shapespecified
			shorthandtext shorthandtext_grid sizetext snap spacingmoving specified_align
			specified_anchor specified_fonts specified_gaprules
			specified_gridflex specified_gridtemplate specifiedcolours
			specifiedmath specifiedmix subcache substitute symbols
			systemfonts taint textindent textmoving textshadow texttransform
			textwrap token tracksmoving transformlist urlparam values variant
			vendors webkitmask whitespacetrim zindexmoving`,
		// Matching, cascade, resolve and store, animations, value maths.
		engine: `
			ancestors animations cascade colourexpr colourfamily compute controlparts
			counters cycles described elementfamily firsts generated gradientdraw interpolate
			keywordfamily lengthfamily linebreak logical measures pathdata pathshape
			plainfamily positiontry properties resolveelement resolvefilter resolvelength
			resolveshadow resolveshape resolvetracks resolvetransform rotate3d
			runningtransitions scope scripted scrollbar sheetchange stylecache
			shapefunc transform3d transitionevents transitions unmatrix varscache`,
		typed:  `property`,
		medium: `container media scrollstate sizes stylerange`,
		fonts:  `fontface fontpalette`,
		markup: `counterstyle default hints`,
	}
}

// declsOf are the declarations 0299 names a home for, apart from their
// file's.
func declsOf() map[cut.Home]string {
	return map[cut.Home]string{
		language: `ParseMediaQueries`,
		// The properties a pseudo-element takes go with the property table.
		engine:    `takesProperty takesDeclared tableName`,
		selectors: `Selector Specificity`,
		typed: `
			Declaration Rule Sheet Keyframes Keyframe PositionTry
			PropertyDefinition CounterStyle`,
	}
}
