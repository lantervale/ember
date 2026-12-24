package main

import (
	"strings"

	"github.com/lantervale/ember/tools/cssmap/internal/cut"
)

// The homes of decision 0299 that take something from ui/css.
const (
	language  cut.Home = "css"
	markup    cut.Home = "html"
	engine    cut.Home = "ember/internal"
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
			align anchor anchorarea anchormoving anchorprops anplusb aspectratio backgroundposition baselines
			borderimage bordershape boxshadow calcsize calcsizemoving clip clipmargin clipmask clippath clipref
			colorlayers colors colourread columnwrap computedmath container containintrinsic containment content
			contentvisibility contrastcolor cornershape cornershorthands counterstyle crossfade cssom cursor declaration
			declared decode decoration deferredcolour discretemoving emphasis expand families features filtertext
			flexmoving flexwrap fontface fontmoving fontpalette fontshorthand fontsizeadjust fontstretch fontstyle
			fontsynthesis fontvariations fontweight function gapmoving gaprules gradient gradientmethod grammar
			gridareas gridlanes hyphenation imagefunction import individualtransforms initialletter inspect
			interactivity join justification keywords late legacygradient maskborder math media motion moving
			movingborders movingcolours movingimages movingoutline nesting objectviewbox opticalsizing origins overlay
			palettemix parse pseudo radius random readalign readelement readlength relativespecified ruleinsets
			rulelists scheme scrollstate selector shapefunc shapeoutside shapespecified sheettext shorthandtext
			shorthandtext_grid sizetext snap spacingmoving specified_align specified_anchor specified_fonts
			specified_gaprules specified_gridflex specified_gridtemplate specifiedcolours specifiedmath specifiedmix
			stylerange substitute symbols systemfonts taint textindent textmoving textshadow texttransform textwrap
			token tracksmoving transformlist urlparam values variant vendors webkitmask whitespacetrim zindexmoving
			laterandom readdisplay readfilter readnames readscrollbar readshadow readsnap readtracks readtransform
			readwhitespace readimage readimageslice readoffsets readshape readshapecommands typedtext contentdeclared
			gridtemplatedeclared imagedeclared textdeclared imagetext readcontent readposition readtext readlayers
			readtimes layerstext timestext definitions customproperties language reader urlmodifiers
			parsescope pseudoselector languageprop languageprops elementunits imagelanguage lateshorthand layerslanguage
			readborders readimagerepeat readrest valuelength words agenttext declaredtokens refusedtext ruletext
			latewhole backgrounddeclared bordershorthand computedvalue matched scripttext customvalue inheritedcustoms
			properties registeredmove`,
		// Matching, cascade, resolve and store, animations, value maths.
		engine: `
			alignfamily ancestors animations cascade colourexpr colourfamily compute conditionreader containerstate
			controlparts counters counterstyleset cycles described elementfamily firsts fontfacerules generated
			gradientdraw interpolate keywordfamily lengthfamily linebreak measures mediarules pathdata pathshape
			plainfamily positiontry resolveelement resolvelength rotate3d runningtransitions scripted scrollbar
			sheetchange stylecache transform3d transitionevents transitions unmatrix varscache displayfamily flagged
			namesfamily resolvefilter resolveshadow resolvetracks resolvetransform scrollbarfamily snapfamily
			whitespacefamily imagefamily bordersides imagesourcefamily answers custommove familyvalues shapevalues
			engineprop engineprops restyler restylereach elementcontext finishstyle inspection propertynames resolve
			shapemoving toplayer agentsheets layered attributenamed borderimagefamily rulefamily resolveshape
			colourvalue imagevalue contentfamily gridtemplatefamily positionfamily textfamily cornerfamily layersfamily
			restfamily timesfamily applydeclaration refusedvalue sheetof subcache drawndecorations elementasked
			elementmeasure imageelement randomnumber registered warning customsplug dropcap elementread
			interpolateshapes interpolatesizes interpolatetext propertytables rulefields settledshares shapingfeatures
			styleattribute tryfallbacks typedhints`,
		typed:  `property sheet`,
		medium: `sizes`,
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
			Declaration Rule Sheet
			PropertyDefinition CounterStyle`,
	}
}
