# What holds ui/css together

Status: **measured** ([ember#888](https://github.com/lantervale/ember/issues/888), part of [ember#867](https://github.com/lantervale/ember/issues/867)), on ember main `8377d327`, with the selectors moved out ([ember#892](https://github.com/lantervale/ember/issues/892)), and light's main beside it, 24 December 2026. The tables are facts of that day; the homes are those of [decision 0299](../99-decisions/0299-the-stylesheet-language-becomes-optional.md).

`tools/cssmap` reads the syntax and the types of `ui/css`, tests apart, and writes every table of this page. **doc-writer runs it, with each update of the diagrams. No other pull request changes this page**, which may be behind `main` until then: nothing compares the two.

```sh
go run ./tools/cssmap -w -users light=../light
```

The home of each file is a table by hand, `tools/cssmap/homes.go`: a file is listed where most of it goes. Whatever names `Token` or `Component` goes to `css`, from any file. **No pull request that adds, renames or removes a file of `ui/css` touches that table.** A new file is *unplaced* and an old name is *gone*: the tool warns of both, nothing fails, and doc-writer puts them right with the next measure. To see today's numbers without writing them, run the command without `-w`.

## What it says

- **By files, the package is one block; by declarations, it is not.** Nearly every file reaches every other, but the circles of declarations are few, and most are a type whose methods are spread over files. Go keeps a method in the package of its type, so that is what binds.
- **`ctx` is the first to break.** It carries the tokens of a value and the style being computed, and its methods read, resolve and store all at once. `parser`, `Declaration` and `Sheet` come next: the parser and the engine share them. `Transitions` and `restyler` are large but almost wholly the engine's: they can move whole once `ctx` is apart.
- **The engine names what 0299 puts above it.** `ember/internal` imports nothing above it, yet the cascade and the animations work on `Declaration`, `Sheet`, `Rule` and `Media`. The record settles it: those types are defined under `ember/internal`, and `ui/style`, `ui/selector` and `ui/media` give them their public names.
- **The selectors have left.** Their types and their matching are in `ember/internal/selectors`, and the two circles they were in are gone. `ui/css` keeps their parser, their CSSOM text and two aliases, `Selector` and `Specificity`: the engine's files still name the first, and can name `selectors.Selector` instead. The lists of what a pseudo-element takes stand in `pseudo.go` beside the parser's table, and the cascade asks them: they go with the property table.
- **The language names what it cannot import.** `css` is outside `ui`, so it cannot see `ui/internal`; it sees `ember/internal`, where the ten packages the engine and the language share now live, and most of its files import `ember/internal/computed` for the computed style. `Dim` is the engine name it uses most: the maths of a value needs a public home in `ui/style`.
- **Six files can go today** without a change: they are listed below. The others wait for a knot.

## The files by home

Token-free is the guard's list (`withoutcss_test.go`). Of the others, *readers* never name the engine (`Computed`, `Node`, `ctx`, `measures`, `restyler`, `Transitions`), *engine, token leak* name it in every declaration that holds a token, and *both* are phase 3's splits.

<!-- cssmap: homes -->

| Home | Files | Lines | Token-free | Readers | Engine, token leak | Both |
|---|---|---|---|---|---|---|
| `css` | 191 | 34312 | 53 | 95 | 1 | 42 |
| `ember/internal` | 89 | 17376 | 80 | 4 | 3 | 2 |
| `ui/style` | 3 | 911 | 2 | 0 | 0 | 1 |
| `ui/selector` | 0 | 0 | 0 | 0 | 0 | 0 |
| `ui/media` | 1 | 122 | 0 | 1 | 0 | 0 |
| `ui/font` | 0 | 0 | 0 | 0 | 0 | 0 |
| `html` | 1 | 23 | 1 | 0 | 0 | 0 |

<!-- end -->

The files `homes.go` does not place yet. What they hold is left out of the crossings and of the knots' homes, unless it names a token, which goes to `css` from any file.

<!-- cssmap: unplaced -->

None.

<!-- end -->

The token-free files of `css` write values back as text: they hold no token, and 0299 gives them to the language all the same.

## What crosses, home by home

Each time a declaration names one of another home. A constant is left out here and below: each home can have its own.

<!-- cssmap: edges -->

| From | To | 0299 allows it | Times | What is named, the most first |
|---|---|---|---|---|
| `css` | `ember/internal` | no | 681 | `ctx`, `shorthands`, `interp`, `specifiedShape`, `same`, `colourExpr`, `lerpf`, `specifiedImage` and 290 more |
| `ember/internal` | `css` | no | 390 | `prop`, `reads`, `Media`, `one`, `Dim`, `ctx.units`, `language`, `colour` and 174 more |
| `ember/internal` | `ui/style` | no | 104 | `Declaration`, `Sheet`, `newRegistry`, `registry.get`, `registration`, `registry`, `PropertyDefinition`, `register` and 2 more |
| `ui/style` | `css` | no | 33 | `Color`, `Warning`, `customFunction`, `rgbText`, `Dim`, `Media`, `Tokenize`, `clamp01` and 19 more |
| `ember/internal` | `ui/selector` | no | 8 | `Selector`, `Specificity` |
| `ui/media` | `css` | no | 6 | `Media`, `Dim`, `Units`, `relUnit` |
| `ember/internal` | `html` | no | 5 | `Default`, `BrowserDefault` |
| `ember/internal` | `ui/media` | no | 1 | `initialUnits` |
| `css` | `ui/style` | yes | 118 | `Declaration`, `Sheet`, `cssWide`, `syntax`, `registration`, `parseSyntax`, `syntaxKind`, `cssNum` and 13 more |
| `css` | `ui/selector` | yes | 14 | `Selector` |
| `ui/style` | `ember/internal` | yes | 5 | `ctx`, `ctx.reader`, `initialStyle`, `measures`, `takesDeclared` |
| `css` | `ui/media` | yes | 3 | `MediaQueries`, `Sizes`, `sourceSize` |
| `ui/media` | `ember/internal` | yes | 2 | `matches`, `viewportSubject` |
| `ui/style` | `ui/selector` | yes | 2 | `Selector` |

<!-- end -->

## Each file

*Leaves it* counts the declarations that go to another home than the file's: those that hold a token in a file of the engine, and the few 0299 names. *What stops the rest* tells, for those that stay, the types whose methods would part from them, the files they name in a home theirs may not import, and the internal packages a home outside `ui` cannot.

<!-- cssmap: files -->

| File | Lines | Goes to | Holds | Leaves it | What stops the rest |
|---|---|---|---|---|---|
| `agentsheets` | 103 | `ember/internal` | token-free |  | → `css`: parse; → `ui/style`: sheet; → `html`: default |
| `align` | 219 | `css` | both |  | → `ember/internal`: alignfamily, compute, described, properties; imports `computed` |
| `alignfamily` | 22 | `ember/internal` | token-free |  |  |
| `ancestors` | 143 | `ember/internal` | token-free |  | → `ui/selector`: selector |
| `anchor` | 99 | `css` | readers |  | imports `computed`, `values` |
| `anchorarea` | 223 | `css` | readers |  |  |
| `anchormoving` | 170 | `css` | both |  | → `ember/internal`: positionfamily; imports `computed` |
| `anchorprops` | 182 | `css` | readers |  | → `ember/internal`: familyvalues, flagged, namesfamily, positionfamily; imports `computed`, `values` |
| `animations` | 661 | `ember/internal` | token-free |  | methods of `prop`; → `css`: compute; → `ui/style`: declaration |
| `anplusb` | 98 | `css` | readers |  |  |
| `answers` | 89 | `ember/internal` | token-free |  | → `css`: function, reader; → `ui/style`: property |
| `applydeclaration` | 318 | `css` | both |  | methods of `ctx`; → `ember/internal`: agentsheets, answers, cascade, compute, cycles, elementcontext, inheritedcustoms, logical, measures, varscache; imports `computed`, `rules` |
| `aspectratio` | 90 | `css` | both |  | → `ember/internal`: interpolate; imports `computed` |
| `attributenamed` | 24 | `ember/internal` | token-free |  |  |
| `backgroundposition` | 128 | `css` | both |  | → `ember/internal`: interpolate; imports `computed` |
| `baselines` | 64 | `css` | token-free |  | → `ember/internal`: interpolate; imports `computed` |
| `borderimage` | 25 | `css` | token-free |  | imports `computed` |
| `borderimagefamily` | 56 | `ember/internal` | token-free |  | → `css`: compute, elementfamily, plainfamily, readimagerepeat, readtracks |
| `bordershape` | 113 | `css` | both |  | → `ember/internal`: interpolate, shapevalues; imports `computed` |
| `bordersides` | 51 | `ember/internal` | token-free |  | → `css`: compute, elementfamily, language, readborders, readelement |
| `boxshadow` | 32 | `css` | token-free |  | imports `computed` |
| `calcsize` | 285 | `css` | both |  | → `ember/internal`: compute, interpolate; imports `computed`, `values` |
| `calcsizemoving` | 36 | `css` | token-free |  | imports `computed` |
| `cascade` | 954 | `ember/internal` | token-free |  | → `css`: compute, declaration; → `ui/style`: declaration, sheet; → `ui/selector`: selector |
| `clip` | 65 | `css` | readers |  | → `ember/internal`: interpolate, shapevalues; imports `computed` |
| `clipmargin` | 104 | `css` | both |  | → `ember/internal`: elementcontext, interpolate, restfamily; imports `computed` |
| `clipmask` | 85 | `css` | token-free |  | imports `computed` |
| `clippath` | 335 | `css` | both |  | → `ember/internal`: interpolate, shapevalues; imports `computed` |
| `clipref` | 151 | `css` | readers |  |  |
| `colorlayers` | 33 | `css` | readers |  | imports `blend` |
| `colors` | 335 | `css` | readers |  | → `ember/internal`: colourexpr; imports `values` |
| `colourexpr` | 33 | `ember/internal` | token-free |  |  |
| `colourfamily` | 193 | `ember/internal` | token-free |  | → `css`: compute, language, latemaker, values |
| `colourread` | 524 | `css` | readers |  | → `ember/internal`: colourexpr, colourvalue; imports `values` |
| `colourvalue` | 19 | `ember/internal` | token-free |  |  |
| `columnwrap` | 21 | `css` | token-free |  | imports `computed` |
| `compute` | 1008 | `ember/internal` | both | 7 of 45 | methods of `prop`; → `css`: colourread, compute, language, readlength, readrest, typedtext |
| `computedmath` | 214 | `css` | engine, token leak |  | methods of `ctx`; → `ember/internal`: elementcontext; imports `computed`, `values` |
| `conditionreader` | 117 | `ember/internal` | token-free |  | → `css`: media, stylerange, values; → `ui/media`: sizes |
| `container` | 124 | `css` | readers |  | → `ember/internal`: conditionreader; imports `conditions`, `values` |
| `containerstate` | 235 | `ember/internal` | token-free |  | → `css`: values; → `ui/style`: sheet |
| `containintrinsic` | 128 | `css` | both |  | → `ember/internal`: elementcontext, interpolate, restfamily; imports `computed` |
| `containment` | 134 | `css` | both |  | → `ember/internal`: interpolate; imports `computed` |
| `content` | 175 | `css` | both |  | → `ember/internal`: contentfamily, namesfamily; imports `computed` |
| `contentdeclared` | 112 | `css` | token-free |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `contentfamily` | 116 | `ember/internal` | token-free |  | → `css`: compute, contentdeclared, language, readcontent |
| `contentvisibility` | 59 | `css` | token-free |  | → `ember/internal`: compute, interpolate; imports `computed` |
| `contrastcolor` | 26 | `css` | readers |  |  |
| `controlparts` | 151 | `ember/internal` | token-free |  |  |
| `cornerfamily` | 23 | `ember/internal` | token-free |  | → `css`: compute, cornershape, elementfamily, language |
| `cornershape` | 202 | `css` | both |  | → `ember/internal`: interpolate; imports `computed`, `values` |
| `cornershorthands` | 231 | `css` | readers |  | → `ember/internal`: properties |
| `counterlonghand` | 61 | `css` | readers |  | imports `computed` |
| `counters` | 394 | `ember/internal` | token-free |  |  |
| `counterstyle` | 365 | `css` | readers |  | imports `computed`, `counterstyles`, `rules`, `values` |
| `counterstyleset` | 74 | `ember/internal` | token-free |  | → `css`: counterstyle, media, parse; → `ui/style`: sheet |
| `crossfade` | 86 | `css` | readers |  | imports `values` |
| `cssom` | 172 | `css` | readers |  | → `ember/internal`: logical, properties; imports `rules` |
| `cursor` | 99 | `css` | readers |  |  |
| `custommove` | 11 | `ember/internal` | token-free |  |  |
| `customproperties` | 117 | `css` | readers |  | → `ember/internal`: animations, customvalue, cycles; imports `computed`, `rules` |
| `customvalue` | 15 | `ember/internal` | token-free |  |  |
| `cycles` | 91 | `ember/internal` | readers | 3 of 7 | methods of `reader`; → `css`: declaration, grammar, reader; → `ui/style`: declaration |
| `declaration` | 302 | `css` | readers | 1 of 22 | → `ember/internal`: logical, properties; imports `rules` |
| `declared` | 380 | `css` | readers |  | → `ember/internal`: inspection, properties; imports `computed`, `rules`, `selectors`, `values` |
| `decode` | 81 | `css` | token-free |  |  |
| `decoration` | 204 | `css` | both |  | methods of `ctx`; → `ember/internal`: elementcontext; imports `computed`, `selectors` |
| `default` | 23 | `html` | token-free |  | imports `agent` |
| `deferredcolour` | 333 | `css` | readers |  | imports `computed`, `values` |
| `definitions` | 99 | `css` | token-free |  | → `ember/internal`: conditionreader; imports `rules` |
| `described` | 97 | `ember/internal` | token-free |  | → `css`: calcsize, compute, language, latemaker, moving, readlength |
| `discretemoving` | 188 | `css` | token-free |  | → `ember/internal`: compute; imports `computed` |
| `displayfamily` | 76 | `ember/internal` | token-free |  | → `css`: compute, language, readdisplay |
| `elementcontext` | 414 | `ember/internal` | token-free |  | → `css`: applydeclaration, compute, late, reader, subcache, values; → `ui/style`: declaration, sheet |
| `elementfamily` | 29 | `ember/internal` | engine, token leak | 1 of 2 |  |
| `elementunits` | 177 | `css` | both |  | methods of `ctx`; → `ember/internal`: colourexpr, colourfamily, compute, containerstate, elementcontext, gradientdraw, measures, resolvelength; imports `computed`, `conditions`, `values` |
| `emphasis` | 146 | `css` | both |  | imports `computed`, `values` |
| `expand` | 907 | `css` | readers |  | → `ember/internal`: properties |
| `families` | 33 | `css` | readers |  | imports `computed` |
| `familyvalues` | 48 | `ember/internal` | token-free |  |  |
| `features` | 151 | `css` | readers |  | imports `computed`, `fontfaces` |
| `filtertext` | 76 | `css` | token-free |  | → `ember/internal`: compute; imports `computed` |
| `finishstyle` | 288 | `ember/internal` | token-free |  | → `css`: decoration, features |
| `firsts` | 383 | `ember/internal` | token-free |  | → `css`: initialletter |
| `flagged` | 42 | `ember/internal` | token-free |  | → `css`: compute, language, latemaker |
| `flexmoving` | 32 | `css` | token-free |  | imports `computed` |
| `flexwrap` | 108 | `css` | readers |  | imports `computed` |
| `fontface` | 419 | `css` | readers |  | imports `computed`, `fontfaces`, `rules` |
| `fontfacerules` | 49 | `ember/internal` | token-free |  | → `ui/style`: sheet |
| `fontmoving` | 48 | `css` | token-free |  | imports `computed` |
| `fontpalette` | 151 | `css` | readers |  | imports `fontfaces`, `rules` |
| `fontshorthand` | 114 | `css` | readers |  |  |
| `fontsizeadjust` | 128 | `css` | both |  | methods of `ctx`; → `ember/internal`: elementcontext, interpolate, measures; imports `computed`, `conditions` |
| `fontstretch` | 14 | `css` | token-free |  | imports `computed` |
| `fontstyle` | 133 | `css` | both |  | → `ember/internal`: interpolate; imports `computed`, `values` |
| `fontsynthesis` | 142 | `css` | both |  | imports `computed` |
| `fontvariations` | 65 | `css` | token-free |  | → `ember/internal`: interpolate; imports `computed` |
| `fontweight` | 12 | `css` | token-free |  | imports `computed` |
| `function` | 386 | `css` | readers |  | methods of `registry`; imports `conditions` |
| `gapmoving` | 28 | `css` | token-free |  | imports `computed` |
| `gaprules` | 241 | `css` | readers |  | imports `computed` |
| `generated` | 407 | `ember/internal` | token-free |  | → `css`: overlay |
| `gradient` | 284 | `css` | readers |  | imports `computed`, `values` |
| `gradientdraw` | 230 | `ember/internal` | token-free |  | → `css`: colors |
| `gradientmethod` | 210 | `css` | readers |  | → `ember/internal`: imagevalue; imports `computed`, `values` |
| `grammar` | 1657 | `css` | readers |  | → `ember/internal`: logical, properties; imports `values` |
| `gridareas` | 273 | `css` | readers |  | imports `computed` |
| `gridlanes` | 115 | `css` | both |  | → `ember/internal`: interpolate; imports `computed` |
| `gridtemplatedeclared` | 101 | `css` | token-free |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `gridtemplatefamily` | 92 | `ember/internal` | token-free |  | → `css`: compute, gridtemplatedeclared, language, readtracks |
| `hyphenation` | 136 | `css` | both |  | → `ember/internal`: interpolate; imports `computed` |
| `imagedeclared` | 35 | `css` | token-free |  | → `ember/internal`: imagevalue; imports `values` |
| `imagefamily` | 224 | `ember/internal` | token-free |  | → `css`: colors, compute, elementunits, imagelanguage |
| `imagefunction` | 110 | `css` | readers |  |  |
| `imagelanguage` | 33 | `css` | token-free |  | → `ember/internal`: elementcontext, imagevalue |
| `imagesourcefamily` | 186 | `ember/internal` | token-free |  | → `css`: compute, elementfamily, imagelanguage, language, readimageslice |
| `imagetext` | 355 | `css` | token-free |  | methods of `ctx`; → `ember/internal`: colourexpr, colourfamily, colourvalue, elementcontext, imagevalue, interpolate, resolveelement, resolvefilter, resolvelength; imports `computed`, `rules`, `values` |
| `imagevalue` | 28 | `ember/internal` | token-free |  |  |
| `import` | 266 | `css` | readers |  | → `ember/internal`: counterstyleset, fontfacerules, keyframesrules; imports `rules` |
| `individualtransforms` | 80 | `css` | token-free |  | imports `computed` |
| `inheritedcustoms` | 40 | `ember/internal` | token-free |  | methods of `registry`; → `ui/style`: property |
| `initialletter` | 114 | `css` | both |  | methods of `restyler`; → `ember/internal`: measures, restyler; imports `computed`, `conditions` |
| `inspect` | 506 | `css` | both |  | methods of `ctx`, `measures`; → `ember/internal`: attributenamed, cascade, compute, elementcontext, inspection, measures, properties, resolveelement; imports `computed`, `values` |
| `inspection` | 625 | `ember/internal` | token-free |  | → `css`: align, applydeclaration, declaration, declared, inspect, moving, parse, pseudo, selector, shorthandtext, token, typedhints, vendors; → `ui/style`: declaration, sheet |
| `interactivity` | 20 | `css` | token-free |  | imports `computed` |
| `interpolate` | 1090 | `ember/internal` | token-free |  | methods of `prop`; → `css`: clippath, compute, shapefunc |
| `join` | 199 | `css` | readers |  | → `ember/internal`: counterstyleset, fontfacerules, keyframesrules; imports `conditions`, `rules` |
| `justification` | 39 | `css` | both |  | imports `computed` |
| `keyframesrules` | 23 | `ember/internal` | token-free |  |  |
| `keywordfamily` | 31 | `ember/internal` | token-free |  |  |
| `keywords` | 196 | `css` | token-free |  |  |
| `language` | 175 | `css` | readers |  | → `ember/internal`: keywordfamily |
| `late` | 436 | `css` | both |  | methods of `ctx`; → `ember/internal`: answers, attributenamed, elementcontext, measures; imports `rules` |
| `latemaker` | 41 | `css` | both |  | → `ember/internal`: elementcontext; imports `rules` |
| `laterandom` | 57 | `css` | readers |  |  |
| `lateshorthand` | 122 | `css` | both |  | methods of `ctx`; → `ember/internal`: elementcontext, properties; imports `rules` |
| `layered` | 45 | `ember/internal` | token-free |  | → `css`: compute, layerslanguage |
| `layersfamily` | 134 | `ember/internal` | token-free |  | → `css`: backgroundposition, compute, layerslanguage, readlayers, webkitmask |
| `layerslanguage` | 37 | `css` | readers |  |  |
| `layerstext` | 49 | `css` | token-free |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `legacygradient` | 128 | `css` | readers |  |  |
| `lengthfamily` | 19 | `ember/internal` | token-free |  | → `css`: readlength |
| `linebreak` | 42 | `ember/internal` | token-free |  |  |
| `logical` | 205 | `ember/internal` | token-free |  | → `ui/style`: declaration |
| `maskborder` | 129 | `css` | token-free |  | imports `computed` |
| `math` | 439 | `css` | both |  | imports `computed`, `values` |
| `measures` | 189 | `ember/internal` | token-free |  | → `css`: media, values; → `ui/style`: property |
| `media` | 494 | `css` | readers |  | → `ember/internal`: conditionreader; imports `conditions`, `values` |
| `mediarules` | 56 | `ember/internal` | token-free |  | → `css`: media; → `ui/style`: sheet |
| `motion` | 207 | `css` | both |  | → `ember/internal`: interpolate, shapevalues; imports `computed` |
| `moving` | 122 | `css` | token-free |  | imports `computed` |
| `movingborders` | 49 | `css` | token-free |  | → `ember/internal`: compute; imports `computed` |
| `movingcolours` | 91 | `css` | token-free |  | imports `computed`, `values` |
| `movingimages` | 32 | `css` | token-free |  | imports `computed` |
| `movingoutline` | 15 | `css` | token-free |  | imports `computed` |
| `namesfamily` | 148 | `ember/internal` | token-free |  | → `css`: compute, language, readnames |
| `nesting` | 153 | `css` | readers |  | imports `selectors` |
| `objectviewbox` | 121 | `css` | both |  | → `ember/internal`: interpolate, shapevalues; imports `computed` |
| `opticalsizing` | 16 | `css` | token-free |  | imports `computed` |
| `origins` | 53 | `css` | token-free |  | → `ember/internal`: interpolate; imports `computed` |
| `overlay` | 57 | `css` | token-free |  | → `ember/internal`: restylereach; imports `computed`, `dom` |
| `palettemix` | 302 | `css` | both |  | → `ember/internal`: interpolate; imports `computed`, `values` |
| `parse` | 1167 | `css` | readers |  | → `ember/internal`: animations, properties; imports `conditions`, `fontfaces`, `rules`, `selectors` |
| `pathdata` | 77 | `ember/internal` | token-free |  | → `css`: moving |
| `pathshape` | 137 | `ember/internal` | token-free |  |  |
| `plainfamily` | 19 | `ember/internal` | engine, token leak | 1 of 2 |  |
| `positionfamily` | 208 | `ember/internal` | token-free |  | → `css`: overlay |
| `positiontry` | 229 | `ember/internal` | both | 3 of 12 | → `css`: applydeclaration, declaration, grammar, positiontry; → `ui/style`: declaration |
| `properties` | 499 | `ember/internal` | token-free |  | → `css`: variant |
| `property` | 779 | `ui/style` | both | 11 of 36 | methods of `reader`; → `css`: definitions, expand, function, grammar, media, parse, property, reader, token, values |
| `pseudo` | 373 | `css` | readers | 3 of 28 | imports `selectors` |
| `radius` | 130 | `css` | readers |  | → `ember/internal`: logical, properties |
| `random` | 548 | `css` | both |  | methods of `ctx`; → `ember/internal`: elementcontext; imports `selectors`, `values` |
| `readalign` | 42 | `css` | readers |  | imports `computed` |
| `readborders` | 17 | `css` | readers |  | → `ember/internal`: compute; imports `values` |
| `readcontent` | 129 | `css` | readers |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `readdisplay` | 65 | `css` | readers |  | imports `computed`, `values` |
| `readelement` | 319 | `css` | readers |  | → `ember/internal`: compute, imagevalue; imports `values` |
| `reader` | 243 | `css` | readers |  | imports `computed`, `conditions`, `rules` |
| `readfilter` | 69 | `css` | readers |  | → `ember/internal`: compute, familyvalues; imports `computed`, `values` |
| `readimage` | 270 | `css` | readers |  | → `ember/internal`: imagevalue; imports `computed`, `values` |
| `readimagerepeat` | 24 | `css` | readers |  | imports `computed` |
| `readimageslice` | 48 | `css` | readers |  | → `ember/internal`: familyvalues, imagevalue; imports `computed`, `values` |
| `readlayers` | 135 | `css` | readers |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `readlength` | 83 | `css` | readers |  | imports `computed`, `values` |
| `readnames` | 74 | `css` | readers |  | → `ember/internal`: namesfamily; imports `computed` |
| `readoffsets` | 177 | `css` | readers |  | → `ember/internal`: shapevalues; imports `computed`, `values` |
| `readposition` | 139 | `css` | readers |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `readrest` | 170 | `css` | readers |  | → `ember/internal`: restfamily; imports `computed`, `values` |
| `readscrollbar` | 28 | `css` | readers |  | → `ember/internal`: scrollbarfamily |
| `readshadow` | 48 | `css` | readers |  | → `ember/internal`: colourvalue, familyvalues; imports `values` |
| `readshape` | 617 | `css` | readers |  | → `ember/internal`: shapevalues; imports `computed`, `outline`, `values` |
| `readshapecommands` | 258 | `css` | readers |  | → `ember/internal`: shapevalues; imports `computed`, `values` |
| `readsnap` | 44 | `css` | readers |  | → `ember/internal`: snapfamily; imports `computed` |
| `readtext` | 130 | `css` | readers |  | → `ember/internal`: compute, familyvalues, textfamily; imports `computed`, `values` |
| `readtimes` | 185 | `css` | readers |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `readtracks` | 177 | `css` | readers |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `readtransform` | 88 | `css` | readers |  | → `ember/internal`: familyvalues; imports `values` |
| `readwhitespace` | 29 | `css` | readers |  | imports `computed` |
| `refusedvalue` | 272 | `css` | token-free |  | → `ember/internal`: familyvalues; imports `computed`, `rules`, `values` |
| `registeredmove` | 25 | `ember/internal` | token-free |  | methods of `registry`; → `ui/style`: property |
| `relativespecified` | 72 | `css` | readers |  | imports `values` |
| `resolveelement` | 368 | `ember/internal` | token-free |  | → `css`: clippath, elementunits, fontsizeadjust, hyphenation, readelement, readlength, values |
| `resolvefilter` | 62 | `ember/internal` | token-free |  | → `css`: elementunits, values |
| `resolvelength` | 88 | `ember/internal` | token-free |  | → `css`: calcsize, elementunits, readlength |
| `resolveshadow` | 45 | `ember/internal` | token-free |  |  |
| `resolveshape` | 222 | `ember/internal` | token-free |  | → `css`: clipref, readlength |
| `resolvetracks` | 81 | `ember/internal` | token-free |  |  |
| `resolvetransform` | 176 | `ember/internal` | token-free |  | → `css`: grammar |
| `restfamily` | 201 | `ember/internal` | token-free |  | → `css`: origins |
| `restyler` | 680 | `ember/internal` | token-free |  | → `css`: compute, media, overlay, parse, token, typedhints; → `ui/style`: declaration, property, sheet |
| `restylereach` | 280 | `ember/internal` | token-free |  | → `css`: typedhints; → `ui/style`: sheet |
| `rotate3d` | 143 | `ember/internal` | token-free |  |  |
| `rulefamily` | 262 | `ember/internal` | engine, token leak | 2 of 12 | → `css`: colourread, compute, elementfamily, language, readelement, rulefamily |
| `ruleinsets` | 197 | `css` | both |  | → `ember/internal`: elementcontext, interpolate, rulefamily; imports `computed` |
| `rulelists` | 158 | `css` | both |  | → `ember/internal`: measures, rulefamily; imports `computed`, `values` |
| `runningtransitions` | 68 | `ember/internal` | token-free |  |  |
| `scheme` | 204 | `css` | readers |  | imports `computed`, `values` |
| `scope` | 79 | `ember/internal` | readers | 2 of 2 |  |
| `scripted` | 156 | `ember/internal` | token-free |  | → `css`: parse, readtimes |
| `scrollbar` | 204 | `ember/internal` | token-free |  | → `ui/style`: declaration |
| `scrollbarfamily` | 76 | `ember/internal` | token-free |  | → `css`: compute, language, readscrollbar |
| `scrollstate` | 75 | `css` | readers |  | imports `conditions` |
| `selector` | 852 | `css` | readers | 2 of 46 | imports `rules`, `selectors` |
| `shapefunc` | 193 | `css` | token-free |  | → `ember/internal`: interpolate; imports `computed` |
| `shapeoutside` | 55 | `css` | both |  | → `ember/internal`: shapevalues; imports `computed` |
| `shapespecified` | 278 | `css` | readers |  |  |
| `shapevalues` | 21 | `ember/internal` | token-free |  |  |
| `sheet` | 11 | `ui/style` | token-free |  |  |
| `sheetchange` | 239 | `ember/internal` | token-free |  | → `ui/style`: sheet; → `ui/selector`: selector |
| `sheetof` | 121 | `ui/style` | token-free |  | → `css`: declaration, parse, refusedvalue, selector |
| `sheettext` | 318 | `css` | token-free |  | imports `conditions`, `rules` |
| `shorthandtext` | 98 | `css` | token-free |  | methods of `Transitions`; → `ember/internal`: inspection, logical, properties, transitions; imports `dom` |
| `shorthandtext_grid` | 250 | `css` | token-free |  | → `ember/internal`: properties |
| `sizes` | 122 | `ui/media` | readers | 3 of 9 | → `css`: media, values |
| `sizetext` | 32 | `css` | token-free |  | imports `computed` |
| `snap` | 54 | `css` | token-free |  | → `ember/internal`: compute, interpolate, snapfamily; imports `computed` |
| `snapfamily` | 74 | `ember/internal` | token-free |  | → `css`: compute, language, readsnap |
| `spacingmoving` | 30 | `css` | token-free |  | imports `computed` |
| `specified_align` | 49 | `css` | readers |  | → `ember/internal`: properties |
| `specified_anchor` | 35 | `css` | readers |  |  |
| `specified_fonts` | 4 | `css` | token-free |  |  |
| `specified_gaprules` | 94 | `css` | readers |  | → `ember/internal`: properties |
| `specified_gridflex` | 262 | `css` | readers |  | → `ember/internal`: properties |
| `specified_gridtemplate` | 134 | `css` | readers |  |  |
| `specifiedcolours` | 123 | `css` | readers |  | imports `values` |
| `specifiedmath` | 642 | `css` | readers |  | imports `computed` |
| `specifiedmix` | 107 | `css` | readers |  |  |
| `stillkeyword` | 15 | `ember/internal` | token-free |  | → `css`: compute, language |
| `stylecache` | 329 | `ember/internal` | token-free |  | → `css`: overlay; → `ui/style`: declaration, sheet |
| `stylerange` | 216 | `css` | readers |  | methods of `conditionReader`; → `ember/internal`: conditionreader, customvalue; imports `computed`, `values` |
| `subcache` | 150 | `css` | both |  | methods of `ctx`; → `ember/internal`: answers, elementcontext, varscache; imports `computed`, `rules` |
| `substitute` | 437 | `css` | both |  | methods of `ctx`; → `ember/internal`: answers, compute, elementcontext, properties |
| `symbols` | 82 | `css` | readers |  | imports `computed`, `counterstyles` |
| `systemfonts` | 68 | `css` | readers |  |  |
| `taint` | 108 | `css` | readers |  |  |
| `textdeclared` | 87 | `css` | token-free |  | → `ember/internal`: familyvalues, textfamily; imports `computed`, `values` |
| `textfamily` | 302 | `ember/internal` | token-free |  | → `css`: compute, fontstyle, fontsynthesis, language, readtext, textindent |
| `textindent` | 130 | `css` | both |  | → `ember/internal`: interpolate; imports `computed` |
| `textmoving` | 40 | `css` | token-free |  | → `ember/internal`: compute; imports `computed` |
| `textshadow` | 24 | `css` | token-free |  | imports `computed` |
| `texttransform` | 85 | `css` | both |  | imports `computed` |
| `textwrap` | 148 | `css` | both |  | → `ember/internal`: compute, interpolate, namesfamily, whitespacefamily; imports `computed` |
| `timesfamily` | 160 | `ember/internal` | token-free |  | → `css`: compute, language, latemaker, readtimes; → `ui/style`: declaration |
| `timestext` | 61 | `css` | token-free |  | imports `computed` |
| `token` | 514 | `css` | readers |  | imports `rules` |
| `tracksmoving` | 139 | `css` | token-free |  | imports `computed` |
| `transform3d` | 164 | `ember/internal` | readers | 1 of 21 | → `css`: grammar |
| `transformlist` | 64 | `css` | token-free |  | → `ember/internal`: transform3d; imports `computed` |
| `transitionevents` | 82 | `ember/internal` | token-free |  |  |
| `transitions` | 1280 | `ember/internal` | token-free |  | → `css`: definitions, media, parse, taint; → `ui/style`: property, sheet |
| `typedhints` | 182 | `css` | token-free |  | imports `agent`, `dom`, `rules`, `selectors` |
| `typedtext` | 665 | `css` | token-free |  | → `ember/internal`: colourexpr, colourvalue, compute, familyvalues, imagevalue, keywordfamily; imports `computed`, `values` |
| `unmatrix` | 242 | `ember/internal` | token-free |  |  |
| `urlmodifiers` | 86 | `css` | readers |  |  |
| `urlparam` | 100 | `css` | readers |  |  |
| `valuelength` | 46 | `ember/internal` | readers | 2 of 4 |  |
| `values` | 347 | `css` | readers |  | imports `computed`, `values` |
| `variant` | 161 | `css` | both |  | → `ember/internal`: interpolate; imports `computed` |
| `varscache` | 146 | `ember/internal` | token-free |  | → `css`: subcache; → `ui/style`: declaration, property |
| `vendors` | 395 | `css` | readers |  |  |
| `webkitmask` | 217 | `css` | readers |  | imports `computed` |
| `whitespacefamily` | 68 | `ember/internal` | token-free |  | → `css`: compute, language, readwhitespace |
| `whitespacetrim` | 181 | `css` | both |  | imports `computed` |
| `zindexmoving` | 19 | `css` | token-free |  | imports `computed` |

<!-- end -->

## The property table

Each entry of `props`, by what builds it, under the file of the function that reads its value; one that reads in place is under the file it is written in. An entry with readers in two files counts in both, one written in a loop counts once.

<!-- cssmap: rows -->

| File of the reader | Entries, by what builds them |
|---|---|
| `anchorprops` | `describedTryOrder().lateProp` 1 |
| `aspectratio` | `plain` 1 |
| `borderimagefamily` | `keyword` 1 |
| `bordershape` | `onElement` 1 |
| `bordersides` | `describedBorderStyle(side).lateProp` 1, `onElement` 1 |
| `clip` | `onElement` 1 |
| `clippath` | `onElement` 1 |
| `compute` | `alignField` 1, `autoColor` 2, `colorField` 1, `currentField` 5, `describedOverflowWrap().lateProp` 1, `describedSmoothing().lateProp` 1, `describedTextColor().lateProp` 1, `describedTextFill().lateProp` 1, `describedVerticalAlign().lateProp` 1, `describedVisibility().lateProp` 1, `describedZIndex().lateProp` 1, `gapField` 2, `justifyContentField` 1, `keyword` 37, `lengthField` 10, `onElement` 27, `plain` 18, `ruleColourList` 2, `ruleInsetField` 1, `ruleStyle` 2, `ruleWidthList` 2, `selfAlignField` 4, `sizeProp` 6, `stillKeyword` 3, `synthesisProp` 4, `templateTracks` 2, `variantProp` 5 |
| `containment` | `plain` 1 |
| `content` | `countersProp` 3 |
| `contentfamily` | `listStyle.lateProp` 1 |
| `contentvisibility` | `keyword` 1 |
| `cornerfamily` | `onElement` 1 |
| `decoration` | `plain` 2 |
| `described` | `describedLength(width, sizeLength).lateProp` 1 |
| `displayfamily` | `describedDisplay().lateProp` 1 |
| `emphasis` | `plain` 1 |
| `families` | `plain` 1 |
| `features` | `plain` 1 |
| `flexwrap` | `plain` 1 |
| `fontface` | `plain` 1 |
| `gridareas` | `plain` 1 |
| `gridlanes` | `plain` 1 |
| `imagefamily` | `imageLayersProp` 2 |
| `imagesourcefamily` | `sliceProp` 3 |
| `initialletter` | `plain` 1 |
| `justification` | `plain` 6 |
| `layersfamily` | `wordLayers` 8 |
| `motion` | `onElement` 2 |
| `namesfamily` | `describedHyphenateCharacter().lateProp` 1, `describedPositionAnchor().lateProp` 1 |
| `objectviewbox` | `onElement` 1 |
| `palettemix` | `plain` 1 |
| `readcontent` | `content.lateProp` 1 |
| `readelement` | `onElement` 13 |
| `readfilter` | `onElement` 2 |
| `readimagerepeat` | `plain` 3 |
| `readimageslice` | `describedFlagged[specifiedImage, listImage]{…}.lateProp` 1, `onElement` 1, `sourceImage{…}.lateProp` 2 |
| `readlayers` | `sizeLayers((func(c *computed.Computed) *[]computed.BackgroundSize literal)).lateProp` 2, `stillLayers((func(c *computed.Computed) *[]computed.BackgroundRepeat literal)).lateProp` 2, `xLayers((func(c *computed.Computed) *[]computed.BackgroundPosition literal)).lateProp` 2, `yLayers((func(c *computed.Computed) *[]computed.BackgroundPosition literal)).lateProp` 2 |
| `readnames` | `describedAnchorNames().lateProp` 1, `describedAnchorScope().lateProp` 1, `describedQuotes().lateProp` 1 |
| `readoffsets` | `onElement` 2 |
| `readposition` | `describedPositionArea().lateProp` 1, `describedPositionVisibility().lateProp` 1, `describedTryFallbacks().lateProp` 1 |
| `readrest` | `describedContainerType().lateProp` 1, `describedOrigin().lateProp` 1, `describedScrollbarColour().lateProp` 1, `onElement` 4 |
| `readscrollbar` | `describedScrollbarGutter().lateProp` 1 |
| `readshadow` | `onElement` 2 |
| `readsnap` | `describedSnapAlign().lateProp` 1, `describedSnapType().lateProp` 1 |
| `readtext` | `describedFontStyle().lateProp` 1, `describedIndent().lateProp` 1, `describedLineClamp().lateProp` 1, `plain` 1 |
| `readtracks` | `onElement` 8 |
| `readtransform` | `onElement` 4 |
| `scheme` | `plain` 1 |
| `scrollbarfamily` | `describedScrollbarWidth().lateProp` 1 |
| `shapeoutside` | `onElement` 1 |
| `snap` | `keyword` 2, `plain` 2 |
| `texttransform` | `plain` 1 |
| `textwrap` | `keyword` 7 |
| `timesfamily` | `animationTimes((func(x *ctx) *[]bool literal)).lateProp` 1, `animationTimes((func(x *ctx) *[]computed.AnimationDirection literal)).lateProp` 1, `animationTimes((func(x *ctx) *[]computed.AnimationFill literal)).lateProp` 1, `animationTimes((func(x *ctx) *[]computed.Composite literal)).lateProp` 1, `animationTimes((func(x *ctx) *[]computed.Easing literal)).lateProp` 1, `animationTimes((func(x *ctx) *[]float32 literal)).lateProp` 3, `animationTimes((func(x *ctx) *[]specifiedAnimationName literal)).lateProp` 1, `transitionTimes((func(x *ctx) *[]bool literal)).lateProp` 1, `transitionTimes((func(x *ctx) *[]computed.Easing literal)).lateProp` 1, `transitionTimes((func(x *ctx) *[]float32 literal)).lateProp` 2, `transitionTimes((func(x *ctx) *[]string literal)).lateProp` 1 |
| `whitespacefamily` | `describedCollapse().lateProp` 1, `describedWrapMode().lateProp` 1 |
| `whitespacetrim` | `plain` 1 |

<!-- end -->

These entries set a flag beside their value, so one typed value has to stand for both. Those a builder makes do too, inside it, and the count below leaves them out:

- `currentField`, for `currentcolor`: `column-rule-color`, `row-rule-color`, `-webkit-text-stroke-color`, `text-decoration-color`, `text-emphasis-color`, `outline-color` and the four `border-*-color`.
- `autoColor`, for `auto`: `accent-color`, `caret-color`.
- `templateTracks`, for `subgrid`: `grid-template-columns`, `grid-template-rows`.

`list-style-image` sets two values and no flag.

<!-- cssmap: flags -->

0 of 293 entries: .

<!-- end -->

## The names others use

A method goes with its type and is not listed. The game uses none.

<!-- cssmap: names -->

| Name | Goes to | Named by |
|---|---|---|
| `Agent` | `ember/internal` | `css`, `light/internal/devtools/inspector` |
| `AnimationCancel` | `ember/internal` | `ui` |
| `AnimationEnd` | `ember/internal` | `ui` |
| `AnimationIteration` | `ember/internal` | `ui` |
| `AnimationStart` | `ember/internal` | `ui` |
| `Author` | `ember/internal` | `css`, `light/internal/devtools/inspector` |
| `Browser` | `css` | `css`, `light/internal/dom`, `ui` |
| `BrowserDefault` | `html` | `ui/export` |
| `Declaration` | `ui/style` | `css` |
| `Declared` | `ember/internal` | `ui` |
| `DeclaredLonghands` | `css` | `css` |
| `Decode` | `css` | `ui`, `ui/internal/reftest` |
| `Default` | `html` | `ui/export` |
| `FontFaceRanks` | `ember/internal` | `ui` |
| `FontFamily` | `css` | `css` |
| `From` | `css` | `ui` |
| `Hint` | `ember/internal` | `css`, `light/internal/devtools/inspector` |
| `Imports` | `css` | `ui` |
| `Inline` | `ember/internal` | `css`, `light/internal/devtools/inspector` |
| `Join` | `css` | `ui` |
| `Load` | `css` | `ui` |
| `Longhand` | `css` | `css` |
| `LonghandsOf` | `css` | `css` |
| `Match` | `ember/internal` | `css`, `light/internal/devtools/inspector`, `ui` |
| `MatchedDeclaration` | `ember/internal` | `css` |
| `Media` | `css` | `css`, `ui`, `ui/internal/assets`, `ui/internal/chrome` |
| `MediaQueries` | `ui/media` | `css` |
| `NewTransitions` | `ember/internal` | `ui` |
| `Origin` | `ember/internal` | `css` |
| `Parse` | `css` | `css`, `light/internal/dom`, `ui`, `ui/internal/sheettest` |
| `ParseInline` | `css` | `css`, `light/internal/dom`, `ui/kit` |
| `ParseMediaQueries` | `css` | `css` |
| `ParseOption` | `css` | `css`, `ui` |
| `ParseRules` | `css` | `ui` |
| `ParseSelectors` | `css` | `css`, `light/internal/dom` |
| `ParseSizes` | `css` | `css` |
| `Prepare` | `ui/style` | `ui` |
| `Property` | `ember/internal` | `css`, `ui` |
| `PropertyDefinition` | `ui/style` | `css`, `ui` |
| `Refused` | `css` | `ui` |
| `RuleText` | `ui/style` | `ui/internal/sheettest`, `ui/kit` |
| `RuleWritten` | `css` | `ui` |
| `RunningTransition` | `ember/internal` | `ui` |
| `ScriptKeyframe` | `ember/internal` | `ui` |
| `ScriptTiming` | `ember/internal` | `ui` |
| `Scripted` | `ember/internal` | `ui` |
| `Selector` | `ui/selector` | `css`, `light/internal/dom` |
| `Sheet` | `ui/style` | `css`, `ui` |
| `SheetText` | `css` | `ui/export` |
| `ShorthandOf` | `css` | `css` |
| `SideShorthands` | `css` | `css` |
| `SpecifiedOf` | `css` | `css` |
| `TransformAt` | `css` | `ui` |
| `TransitionCancel` | `ember/internal` | `ui` |
| `TransitionEnd` | `ember/internal` | `ui` |
| `TransitionRun` | `ember/internal` | `ui` |
| `TransitionStart` | `ember/internal` | `ui` |
| `Transitions` | `ember/internal` | `ui` |
| `Warning` | `css` | `css`, `ui` |
| `WithImports` | `css` | `ui` |

Named by nobody outside `ui/css`, tests apart: `AnimationEvent`, `AnimationEventKind`, `AtKeyword`, `BadString`, `BadURL`, `CDC`, `CDO`, `Colon`, `Color`, `Comma`, `Component`, `Compute`, `Delim`, `Dim`, `Dimension`, `EOF`, `Function`, `Hash`, `Ident`, `Import`, `Kind`, `LBrace`, `LBracket`, `LParen`, `Number`, `Percentage`, `Pos`, `RBrace`, `RBracket`, `RParen`, `RuleSource`, `SelectorError`, `Semicolon`, `SheetOf`, `Sizes`, `Specificity`, `Specified`, `String`, `Token`, `Tokenize`, `TransitionEvent`, `TransitionEventKind`, `URL`, `Units`, `Whitespace`, `WholeCounterStyles`, `WholeFocus`, `WholeFonts`, `WholeMedia`, `WholeMediaRead`, `WholePreferences`, `WholeProperty`, `WholeScale`, `WholeSheets`, `WholeTitleBar`, `WholeUnsaid`, `WholeViewport`.

<!-- end -->

## The files that can go today

All they hold goes to one home that may take it, and so does all they name.

<!-- cssmap: ready -->

`attributenamed.go`, `colourexpr.go`, `colourvalue.go`, `custommove.go`, `customvalue.go`, `decode.go`, `familyvalues.go`, `imagevalue.go`, `keyframesrules.go`, `keywords.go`, `pathshape.go`, `shapevalues.go`, `sheet.go`

<!-- end -->

## The cycles to break first

A knot is a group of declarations that name each other in a circle, a type and its methods being one: none can leave without the rest. These cross homes, so the cut waits for them. The last column gives, in order, the types whose methods should become functions, or go to a second type, and the size of the largest knot after each.

<!-- cssmap: knots -->

| Declarations | Files | Homes | Types to part from their methods, and the largest knot then left |
|---|---|---|---|
| 582 | `align`, `alignfamily`, `anchorprops`, `animations`, `answers`, `applydeclaration`, `aspectratio`, `borderimagefamily` and 97 more | `css` 279, `ember/internal` 296, `ui/style` 7 | `parser` 476, `ctx` 383, `reader` 307, `override` 45, `measures` 19 |
| 103 | `animations`, `containerstate`, `inspection`, `runningtransitions`, `scripted`, `shorthandtext`, `transitionevents`, `transitions` | `css` 1, `ember/internal` 102 | `Transitions` 10 |
| 89 | `controlparts`, `counters`, `elementcontext`, `firsts`, `generated`, `initialletter`, `positiontry`, `restyler` and 3 more | `css` 1, `ember/internal` 88 | `restyler` 13 |

<!-- end -->

The files that reach each other, whatever their homes:

<!-- cssmap: tangles -->

| Files | Which |
|---|---|
| 241 | `agentsheets`, `align`, `alignfamily`, `ancestors`, `anchor`, `anchorarea`, `anchormoving`, `anchorprops` and 233 more |

<!-- end -->

## The cut sets

Once the crossings above are gone, these are the files of each home that still need each other and so move in one step. A file that goes alone can move after what it names.

<!-- cssmap: sets -->

| Home | Files that go together | Files that go alone |
|---|---|---|
| `css` | **130**: align, anchor, anchorarea, anchorprops, anplusb, applydeclaration, aspectratio, backgroundposition, bordershape, calcsize, clip, clipmargin, clippath, clipref, colorlayers, colors, colourread, computedmath, container, containintrinsic, containment, content, contrastcolor, cornershape, cornershorthands, counterlonghand, counterstyle, crossfade, cssom, cursor, customproperties, declaration, declared, decoration, deferredcolour, definitions, discretemoving, elementunits, emphasis, expand, features, flexwrap, fontface, fontpalette, fontsizeadjust, fontstyle, fontsynthesis, function, gaprules, gradient, gradientmethod, grammar, gridareas, gridlanes, hyphenation, imagedeclared, imagefunction, imagetext, import, initialletter, inspect, join, justification, language, late, latemaker, laterandom, lateshorthand, layerstext, legacygradient, math, media, motion, movingcolours, nesting, objectviewbox, palettemix, parse, pseudo, radius, random, readalign, readdisplay, readelement, reader, readfilter, readimage, readlayers, readlength, readoffsets, readposition, readrest, readshadow, readshape, readshapecommands, readtext, relativespecified, ruleinsets, rulelists, scheme, scrollstate, selector, shapefunc, shapeoutside, sheettext, shorthandtext_grid, specified_anchor, specified_gridflex, specifiedcolours, specifiedmath, specifiedmix, stylerange, subcache, substitute, symbols, systemfonts, taint, textdeclared, textindent, texttransform, textwrap, timestext, typedtext, urlmodifiers, urlparam, values, variant, vendors, webkitmask, whitespacetrim | anchormoving, baselines, borderimage, boxshadow, calcsizemoving, clipmask, columnwrap, contentdeclared, contentvisibility, decode, families, filtertext, flexmoving, fontmoving, fontshorthand, fontstretch, fontvariations, fontweight, gapmoving, gridtemplatedeclared, imagelanguage, individualtransforms, interactivity, keywords, layerslanguage, maskborder, moving, movingborders, movingimages, movingoutline, opticalsizing, origins, overlay, readborders, readcontent, readimagerepeat, readimageslice, readnames, readscrollbar, readsnap, readtimes, readtracks, readtransform, readwhitespace, refusedvalue, shapespecified, shorthandtext, sizetext, snap, spacingmoving, specified_align, specified_fonts, specified_gaprules, specified_gridtemplate, textmoving, textshadow, token, tracksmoving, transformlist, typedhints, zindexmoving |
| `ember/internal` | **59**: animations, answers, bordersides, cascade, colourfamily, compute, conditionreader, containerstate, contentfamily, controlparts, cornerfamily, counters, counterstyleset, described, elementcontext, finishstyle, firsts, flagged, generated, gradientdraw, gridtemplatefamily, imagefamily, imagesourcefamily, inspection, interpolate, keywordfamily, layered, layersfamily, lengthfamily, linebreak, measures, mediarules, pathdata, positionfamily, positiontry, resolveelement, resolvefilter, resolvelength, resolveshadow, resolveshape, resolvetracks, resolvetransform, restfamily, restyler, restylereach, rotate3d, rulefamily, runningtransitions, scripted, scrollbar, sheetchange, stylecache, textfamily, timesfamily, transform3d, transitionevents, transitions, unmatrix, varscache | agentsheets, alignfamily, ancestors, attributenamed, borderimagefamily, colourexpr, colourvalue, custommove, customvalue, cycles, displayfamily, elementfamily, familyvalues, fontfacerules, imagevalue, inheritedcustoms, keyframesrules, logical, namesfamily, pathshape, plainfamily, properties, registeredmove, scope, scrollbarfamily, shapevalues, snapfamily, stillkeyword, valuelength, whitespacefamily |
| `ui/style` |  | property, sheet, sheetof |
| `ui/selector` |  |  |
| `ui/media` |  | sizes |
| `ui/font` |  |  |
| `html` |  | default |

<!-- end -->
