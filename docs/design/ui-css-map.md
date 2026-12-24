# What holds ui/css together

Status: **measured** ([ember#888](https://github.com/lantervale/ember/issues/888), part of [ember#867](https://github.com/lantervale/ember/issues/867)), on ember main `1bf2806e`, with the selectors moved out ([ember#892](https://github.com/lantervale/ember/issues/892)), and light's main beside it, 24 December 2026. The tables are facts of that day; the homes are those of [decision 0299](../99-decisions/0299-the-stylesheet-language-becomes-optional.md).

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
- **The language names what it cannot import.** `css` is outside `ui`, so it cannot see `ui/internal`; it sees `ember/internal`, where the eleven packages the engine and the language share now live, and most of its files import `ember/internal/computed` for the computed style. `Dim` is the engine name it uses most: the maths of a value needs a public home in `ui/style`.
- **Six files can go today** without a change: they are listed below. The others wait for a knot.

## The files by home

Token-free is the guard's list (`withoutcss_test.go`). Of the others, *readers* never name the engine (`Computed`, `Node`, `ctx`, `measures`, `restyler`, `Transitions`), *engine, token leak* name it in every declaration that holds a token, and *both* are phase 3's splits.

<!-- cssmap: homes -->

| Home | Files | Lines | Token-free | Readers | Engine, token leak | Both |
|---|---|---|---|---|---|---|
| `css` | 205 | 33896 | 64 | 113 | 0 | 28 |
| `ember/internal` | 108 | 19030 | 106 | 2 | 0 | 0 |
| `ui/style` | 2 | 846 | 1 | 0 | 0 | 1 |
| `ui/selector` | 0 | 0 | 0 | 0 | 0 | 0 |
| `ui/media` | 1 | 102 | 0 | 1 | 0 | 0 |
| `ui/font` | 0 | 0 | 0 | 0 | 0 | 0 |
| `html` | 0 | 0 | 0 | 0 | 0 | 0 |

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
| `css` | `ember/internal` | no | 283 | `shorthands`, `knownProperties`, `colourExpr`, `specifiedImage`, `Warning`, `specifiedGradient`, `specifiedColour`, `logical` and 89 more |
| `ember/internal` | `ui/style` | no | 78 | `Declaration`, `Sheet` |
| `ember/internal` | `css` | no | 52 | `Dim`, `Media`, `Units`, `imageTextOf`, `colour`, `reader`, `imageText`, `readBack` and 22 more |
| `ui/style` | `css` | no | 27 | `Color`, `customFunction`, `rgbText`, `Dim`, `Tokenize`, `clamp01`, `componentsOf`, `definition.holds` and 15 more |
| `ember/internal` | `ui/selector` | no | 8 | `Selector`, `Specificity` |
| `ui/media` | `css` | no | 3 | `Media`, `Dim` |
| `css` | `ui/style` | yes | 114 | `Declaration`, `Sheet`, `cssWide`, `syntax`, `parseSyntax`, `registration`, `registry`, `registry.get` and 13 more |
| `css` | `ui/selector` | yes | 13 | `Selector` |
| `ui/style` | `ember/internal` | yes | 6 | `registeredProperties`, `Transitions`, `Transitions.redefine`, `blankElement`, `registrarPlug` |
| `css` | `ui/media` | yes | 3 | `MediaQueries`, `Sizes`, `sourceSize` |
| `ui/media` | `ember/internal` | yes | 2 | `matches`, `viewportSubject` |

<!-- end -->

## What the language takes of the engine

The names of the engine that the language's declarations use; the constants are left out, as in the crossings table, and counted under it. Decision 0301 keeps some after the cut, the contract between the two halves: the questions a value asks of its element, one element read back, the plugs and what they answer. The list is `tools/cssmap/contract.go`, held to the record by a test, so a name joins it only with the record. The second row is the one that must reach zero before the cut; `go run ./tools/cssmap -contract` prints this table alone.

<!-- cssmap: contract -->

| Names of the engine the language uses | Names | Uses | The most used first |
|---|---|---|---|
| The contract of 0301 | 24 | 41 | `answers`, `elementRead.units`, `elementRead`, `elementRead.style`, `fontDeclarations`, `fontReads`, `inspectedElement`, `inspectedElement.ownInitial` and 16 more |
| **To reach zero before the cut** | 59 | 200 | `shorthands`, `knownProperties`, `colourExpr`, `Warning`, `specifiedColour`, `logical`, `specifiedShadow`, `specifiedTrack` and 51 more |

Constants are left out, as in the crossings table: 224, named 594 times.

To move, by declaring file: `propertytables`: `shorthands` (35), `knownProperties` (14), `logical` (6), `flowShorthands` (4), `longhandsOf` (3), `flowOf` (2), `orderIndex` (2), `physical` (2), `flow` (1), `order` (1); `familyvalues`: `specifiedShadow` (6), `specifiedTrack` (6), `specifiedLayerSize` (5), `specifiedTry` (4), `specifiedAxisPosition` (3), `specifiedCounter` (3), `specifiedTrackRepeat` (3), `specifiedArea` (2), `specifiedContent` (2), `specifiedContentPart` (2), `specifiedFilter` (2), `specifiedFontStyle` (2), `specifiedIndent` (2), `specifiedTemplate` (2), `specifiedTransformOp` (2), `specifiedVertical` (2), `areaWord` (1), `specifiedAnimationName` (1), `specifiedImageSlice` (1), `specifiedImageWidth` (1), `specifiedRotation` (1), `specifiedScaling` (1), `specifiedTranslation` (1); `colourexpr`: `colourExpr` (13), `functionExpr` (5), `plainExpr` (5), `colourEnv` (3), `currentExpr` (3), `elementUnits` (3), `channelExpr` (2), `contrastExpr` (2), `lightDarkExpr` (2), `mixExpr` (2), `systemExpr` (2), `alphaExpr` (1), `layersExpr` (1); `warning`: `Warning` (10); `colourvalue`: `specifiedColour` (7); `colourfamily`: `sRGBOf` (2), `sideOfScheme` (1); `cycles`: `reader.cycle` (2), `reader.unitCycles` (1); `randomnumber`: `randomBase` (2), `elementKey` (1); `sheetof`: `notTaken` (1), `takenBy` (1); `custommove`: `customMove` (1); `measures`: `snappedTo` (1); `positiontry`: `tryLonghands` (1).

Of the contract, declared nowhere in `ui/css` today: `imageWriterPlug`.

<!-- end -->

## Each file

*Leaves it* counts the declarations that go to another home than the file's: those that hold a token in a file of the engine, and the few 0299 names. *What stops the rest* tells, for those that stay, the types whose methods would part from them, the files they name in a home theirs may not import, and the internal packages a home outside `ui` cannot.

<!-- cssmap: files -->

| File | Lines | Goes to | Holds | Leaves it | What stops the rest |
|---|---|---|---|---|---|
| `agentsheets` | 115 | `ember/internal` | token-free |  | → `css`: parse; → `ui/style`: sheet |
| `agenttext` | 35 | `css` | token-free |  | imports `agent` |
| `align` | 200 | `css` | readers |  | → `ember/internal`: propertytables; imports `computed` |
| `alignfamily` | 22 | `ember/internal` | token-free |  |  |
| `ancestors` | 143 | `ember/internal` | token-free |  | → `ui/selector`: selector |
| `anchor` | 99 | `css` | readers |  | imports `computed`, `values` |
| `anchorarea` | 222 | `css` | readers |  |  |
| `anchormoving` | 170 | `css` | both |  | imports `computed` |
| `anchorprops` | 167 | `css` | readers |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `animations` | 664 | `ember/internal` | token-free |  | → `ui/style`: declaration |
| `anplusb` | 98 | `css` | readers |  |  |
| `answers` | 110 | `ember/internal` | token-free |  | → `css`: values |
| `applydeclaration` | 226 | `ember/internal` | token-free |  | → `ui/style`: declaration |
| `aspectratio` | 62 | `css` | both |  | imports `computed` |
| `attributenamed` | 22 | `ember/internal` | token-free |  |  |
| `backgrounddeclared` | 155 | `css` | token-free |  |  |
| `backgroundposition` | 115 | `css` | both |  | imports `computed` |
| `baselines` | 33 | `css` | token-free |  | imports `computed` |
| `borderimage` | 25 | `css` | token-free |  | imports `computed` |
| `borderimagefamily` | 73 | `ember/internal` | token-free |  |  |
| `bordershape` | 70 | `css` | both |  | imports `computed`, `values` |
| `bordershorthand` | 73 | `css` | token-free |  | → `ember/internal`: propertytables; imports `properties` |
| `bordersides` | 50 | `ember/internal` | token-free |  |  |
| `boxshadow` | 32 | `css` | token-free |  | imports `computed` |
| `calcsize` | 153 | `css` | readers |  | imports `computed`, `values` |
| `calcsizemoving` | 36 | `css` | token-free |  | imports `computed` |
| `cascade` | 969 | `ember/internal` | token-free |  | → `ui/selector`: selector |
| `clip` | 46 | `css` | readers |  | imports `values` |
| `clipmargin` | 96 | `css` | both |  | imports `computed` |
| `clipmask` | 85 | `css` | token-free |  | imports `computed` |
| `clippath` | 209 | `css` | both |  | imports `computed`, `values` |
| `clipref` | 151 | `css` | readers |  |  |
| `colorlayers` | 33 | `css` | readers |  | imports `blend` |
| `colors` | 335 | `css` | readers |  | → `ember/internal`: colourexpr; imports `values` |
| `colourexpr` | 33 | `ember/internal` | token-free |  |  |
| `colourfamily` | 180 | `ember/internal` | token-free |  | → `css`: values |
| `colourread` | 535 | `css` | readers |  | → `ember/internal`: colourexpr, colourvalue; imports `values` |
| `colourvalue` | 19 | `ember/internal` | token-free |  |  |
| `columnwrap` | 21 | `css` | token-free |  | imports `computed` |
| `compute` | 210 | `ember/internal` | token-free |  |  |
| `computedmath` | 214 | `css` | both |  | → `ember/internal`: elementread; imports `computed`, `values` |
| `computedvalue` | 204 | `css` | token-free |  | → `ember/internal`: elementread, inspection, propertytables; imports `computed`, `dom`, `properties`, `selectors` |
| `conditionreader` | 107 | `ember/internal` | token-free |  |  |
| `container` | 124 | `css` | readers |  | imports `conditions`, `values` |
| `containerstate` | 240 | `ember/internal` | token-free |  |  |
| `containintrinsic` | 88 | `css` | both |  | imports `computed` |
| `containment` | 129 | `css` | both |  | imports `computed` |
| `content` | 164 | `css` | readers |  | imports `computed` |
| `contentdeclared` | 112 | `css` | token-free |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `contentfamily` | 129 | `ember/internal` | token-free |  |  |
| `contentvisibility` | 27 | `css` | token-free |  | imports `computed` |
| `contrastcolor` | 26 | `css` | readers |  |  |
| `controlparts` | 151 | `ember/internal` | token-free |  |  |
| `cornerfamily` | 65 | `ember/internal` | token-free |  |  |
| `cornershape` | 142 | `css` | both |  | imports `computed`, `values` |
| `cornershorthands` | 231 | `css` | readers |  | → `ember/internal`: propertytables |
| `counters` | 394 | `ember/internal` | token-free |  |  |
| `counterstyle` | 327 | `css` | readers |  | imports `computed`, `counterstyles`, `rules`, `values` |
| `counterstyleset` | 47 | `ember/internal` | token-free |  | → `css`: media; → `ui/style`: sheet |
| `crossfade` | 86 | `css` | readers |  | imports `values` |
| `cssom` | 176 | `css` | readers |  | → `ember/internal`: propertytables; imports `rules` |
| `cursor` | 99 | `css` | readers |  |  |
| `custommove` | 11 | `ember/internal` | token-free |  |  |
| `customproperties` | 188 | `css` | readers |  | → `ember/internal`: answers, applydeclaration, customsplug, cycles; imports `computed`, `rules` |
| `customsplug` | 40 | `ember/internal` | token-free |  | → `ui/style`: declaration |
| `customvalue` | 15 | `css` | token-free |  |  |
| `cycles` | 85 | `ember/internal` | readers | 3 of 6 | methods of `reader`; → `css`: declaration, grammar, reader; → `ui/style`: declaration |
| `declaration` | 317 | `css` | readers | 1 of 24 | → `ember/internal`: propertytables; imports `rules` |
| `declared` | 587 | `css` | readers |  | → `ember/internal`: propertytables; imports `computed`, `properties`, `rules`, `selectors`, `values` |
| `declaredtokens` | 115 | `css` | readers |  | → `ember/internal`: elementread, propertytables; imports `rules` |
| `decode` | 81 | `css` | token-free |  |  |
| `decoration` | 137 | `css` | readers |  | imports `computed` |
| `deferredcolour` | 333 | `css` | readers |  | imports `computed`, `values` |
| `definitions` | 104 | `css` | token-free |  | imports `conditions`, `rules` |
| `described` | 40 | `ember/internal` | token-free |  |  |
| `discretemoving` | 188 | `css` | token-free |  | imports `computed` |
| `displayfamily` | 71 | `ember/internal` | token-free |  |  |
| `drawndecorations` | 75 | `ember/internal` | token-free |  |  |
| `dropcap` | 74 | `ember/internal` | token-free |  |  |
| `elementasked` | 74 | `ember/internal` | token-free |  |  |
| `elementcontext` | 414 | `ember/internal` | token-free |  | → `css`: values; → `ui/style`: declaration, sheet |
| `elementfamily` | 18 | `ember/internal` | token-free |  |  |
| `elementmeasure` | 153 | `ember/internal` | token-free |  | → `css`: values |
| `elementread` | 71 | `ember/internal` | token-free |  | → `css`: values; → `ui/style`: declaration |
| `elementunits` | 35 | `css` | readers |  | → `ember/internal`: colourexpr, colourfamily, gradientdraw; imports `values` |
| `emphasis` | 142 | `css` | both |  | imports `computed`, `values` |
| `engineprop` | 81 | `ember/internal` | token-free |  |  |
| `engineprops` | 801 | `ember/internal` | token-free |  |  |
| `expand` | 910 | `css` | readers |  | → `ember/internal`: propertytables; imports `properties` |
| `families` | 33 | `css` | readers |  | imports `computed` |
| `familyvalues` | 48 | `ember/internal` | token-free |  |  |
| `features` | 54 | `css` | readers |  | imports `computed`, `fontfaces` |
| `filtertext` | 76 | `css` | token-free |  | imports `computed` |
| `finishstyle` | 288 | `ember/internal` | token-free |  |  |
| `firsts` | 383 | `ember/internal` | token-free |  |  |
| `flagged` | 32 | `ember/internal` | token-free |  |  |
| `flexmoving` | 32 | `css` | token-free |  | imports `computed` |
| `flexwrap` | 106 | `css` | readers |  | imports `computed` |
| `fontface` | 419 | `css` | readers |  | imports `computed`, `fontfaces`, `rules` |
| `fontfacerules` | 21 | `ember/internal` | token-free |  | → `ui/style`: sheet |
| `fontmoving` | 48 | `css` | token-free |  | imports `computed` |
| `fontpalette` | 151 | `css` | readers |  | imports `fontfaces`, `rules` |
| `fontshorthand` | 114 | `css` | readers |  |  |
| `fontsizeadjust` | 86 | `css` | both |  | imports `computed` |
| `fontstretch` | 14 | `css` | token-free |  | imports `computed` |
| `fontstyle` | 78 | `css` | both |  | imports `computed`, `values` |
| `fontsynthesis` | 127 | `css` | both |  | imports `computed` |
| `fontvariations` | 25 | `css` | token-free |  | imports `computed` |
| `fontweight` | 12 | `css` | token-free |  | imports `computed` |
| `function` | 386 | `css` | readers |  | methods of `registry`; imports `conditions` |
| `gapmoving` | 28 | `css` | token-free |  | imports `computed` |
| `gaprules` | 234 | `css` | readers |  | imports `computed` |
| `generated` | 407 | `ember/internal` | token-free |  |  |
| `gradient` | 284 | `css` | readers |  | imports `computed`, `values` |
| `gradientdraw` | 235 | `ember/internal` | token-free |  | → `css`: colors |
| `gradientmethod` | 205 | `css` | readers |  | → `ember/internal`: imagevalue; imports `computed`, `values` |
| `grammar` | 1673 | `css` | readers |  | → `ember/internal`: propertytables; imports `computed`, `values` |
| `gridareas` | 273 | `css` | readers |  | imports `computed` |
| `gridlanes` | 93 | `css` | both |  | imports `computed` |
| `gridtemplatedeclared` | 101 | `css` | token-free |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `gridtemplatefamily` | 90 | `ember/internal` | token-free |  |  |
| `hyphenation` | 77 | `css` | both |  | imports `computed` |
| `imagedeclared` | 35 | `css` | token-free |  | → `ember/internal`: imagevalue; imports `values` |
| `imageelement` | 20 | `ember/internal` | token-free |  |  |
| `imagefamily` | 224 | `ember/internal` | token-free |  | → `css`: colors, imagelanguage, imagetext |
| `imagefunction` | 110 | `css` | readers |  |  |
| `imagelanguage` | 32 | `css` | token-free |  | → `ember/internal`: imagevalue; imports `computed`, `rules`, `values` |
| `imagesourcefamily` | 185 | `ember/internal` | token-free |  | → `css`: imagelanguage, imagetext |
| `imagetext` | 361 | `css` | token-free |  | → `ember/internal`: colourexpr, colourfamily, colourvalue, imagevalue; imports `computed`, `rules`, `values` |
| `imagevalue` | 28 | `ember/internal` | token-free |  |  |
| `import` | 266 | `css` | readers |  | imports `rules` |
| `individualtransforms` | 80 | `css` | token-free |  | imports `computed` |
| `inheritedcustoms` | 37 | `css` | token-free |  | methods of `registry`; imports `computed` |
| `initialletter` | 42 | `css` | readers |  | imports `computed` |
| `inspect` | 495 | `css` | both |  | → `ember/internal`: elementread, inspection, propertytables; imports `computed`, `properties`, `values` |
| `inspection` | 310 | `ember/internal` | token-free |  | → `ui/style`: declaration, sheet |
| `interactivity` | 18 | `css` | token-free |  | imports `computed` |
| `interpolate` | 1076 | `ember/internal` | token-free |  |  |
| `interpolateshapes` | 167 | `ember/internal` | token-free |  |  |
| `interpolatesizes` | 155 | `ember/internal` | token-free |  |  |
| `interpolatetext` | 278 | `ember/internal` | token-free |  |  |
| `join` | 253 | `css` | readers |  | → `ember/internal`: warning; imports `conditions`, `rules` |
| `justification` | 34 | `css` | both |  | imports `computed` |
| `keywordfamily` | 16 | `ember/internal` | token-free |  |  |
| `keywords` | 116 | `css` | token-free |  |  |
| `language` | 174 | `css` | readers |  |  |
| `languageprop` | 55 | `css` | readers |  |  |
| `languageprops` | 637 | `css` | readers |  | → `ember/internal`: propertytables; imports `computed`, `values` |
| `late` | 378 | `css` | readers |  | imports `computed`, `rules` |
| `laterandom` | 110 | `css` | readers |  | → `ember/internal`: randomnumber; imports `values` |
| `lateshorthand` | 78 | `css` | readers |  | → `ember/internal`: propertytables, settledshares |
| `latewhole` | 53 | `css` | readers |  | → `ember/internal`: answers; imports `rules` |
| `layered` | 43 | `ember/internal` | token-free |  |  |
| `layersfamily` | 127 | `ember/internal` | token-free |  |  |
| `layerslanguage` | 50 | `css` | readers |  |  |
| `layerstext` | 68 | `css` | token-free |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `legacygradient` | 128 | `css` | readers |  |  |
| `lengthfamily` | 19 | `ember/internal` | token-free |  | → `css`: readlength |
| `linebreak` | 42 | `ember/internal` | token-free |  |  |
| `maskborder` | 122 | `css` | token-free |  | imports `computed` |
| `matched` | 171 | `css` | token-free |  | → `ember/internal`: inspection, propertytables, transitions; imports `conditions`, `dom`, `rules` |
| `math` | 439 | `css` | both |  | imports `computed`, `values` |
| `measures` | 200 | `ember/internal` | token-free |  |  |
| `media` | 494 | `css` | readers |  | imports `conditions`, `values` |
| `mediarules` | 57 | `ember/internal` | token-free |  |  |
| `motion` | 149 | `css` | both |  | imports `computed`, `values` |
| `moving` | 116 | `css` | token-free |  | imports `computed` |
| `movingborders` | 49 | `css` | token-free |  | imports `computed` |
| `movingcolours` | 91 | `css` | token-free |  | imports `computed`, `values` |
| `movingimages` | 32 | `css` | token-free |  | imports `computed` |
| `movingoutline` | 15 | `css` | token-free |  | imports `computed` |
| `namesfamily` | 111 | `ember/internal` | token-free |  |  |
| `nesting` | 153 | `css` | readers |  | imports `selectors` |
| `objectviewbox` | 78 | `css` | both |  | imports `computed`, `values` |
| `opticalsizing` | 14 | `css` | token-free |  | imports `computed` |
| `origins` | 36 | `css` | token-free |  | imports `computed` |
| `overlay` | 14 | `css` | token-free |  | imports `computed` |
| `palettemix` | 262 | `css` | both |  | imports `computed`, `values` |
| `parse` | 1145 | `css` | readers |  | → `ember/internal`: engineprop, propertytables, sheetof, styleattribute, warning; imports `conditions`, `fontfaces`, `rules`, `selectors` |
| `parsescope` | 79 | `css` | readers |  | imports `rules`, `selectors` |
| `pathdata` | 77 | `ember/internal` | token-free |  |  |
| `pathshape` | 137 | `ember/internal` | token-free |  |  |
| `plainfamily` | 14 | `ember/internal` | token-free |  |  |
| `positionfamily` | 213 | `ember/internal` | token-free |  |  |
| `positiontry` | 182 | `ember/internal` | readers | 3 of 12 | methods of `readBack`; → `css`: declaration, declaredtokens, grammar, positiontry; → `ui/style`: declaration |
| `properties` | 51 | `css` | token-free |  | → `ember/internal`: propertytables |
| `property` | 835 | `ui/style` | both | 11 of 42 | methods of `reader`; → `css`: definitions, expand, function, grammar, parse, property, reader, token, values |
| `propertynames` | 206 | `ember/internal` | token-free |  |  |
| `propertytables` | 29 | `ember/internal` | token-free |  |  |
| `pseudo` | 215 | `css` | token-free | 3 of 19 | imports `selectors` |
| `pseudoselector` | 167 | `css` | readers |  | imports `selectors` |
| `radius` | 128 | `css` | readers |  | → `ember/internal`: propertytables |
| `random` | 554 | `css` | readers |  | → `ember/internal`: elementread; imports `selectors`, `values` |
| `randomnumber` | 25 | `ember/internal` | token-free |  |  |
| `readalign` | 42 | `css` | readers |  | imports `computed` |
| `readborders` | 17 | `css` | readers |  | imports `values` |
| `readcontent` | 129 | `css` | readers |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `readdisplay` | 65 | `css` | readers |  | imports `computed`, `values` |
| `readelement` | 319 | `css` | readers |  | → `ember/internal`: imagevalue; imports `values` |
| `reader` | 200 | `css` | readers |  | → `ember/internal`: answers |
| `readfilter` | 69 | `css` | readers |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `readimage` | 270 | `css` | readers |  | → `ember/internal`: imagevalue; imports `computed`, `values` |
| `readimagerepeat` | 24 | `css` | readers |  | imports `computed` |
| `readimageslice` | 48 | `css` | readers |  | → `ember/internal`: familyvalues, imagevalue; imports `computed`, `values` |
| `readlayers` | 135 | `css` | readers |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `readlength` | 83 | `css` | readers |  | imports `computed`, `values` |
| `readnames` | 77 | `css` | readers |  | imports `computed`, `values` |
| `readoffsets` | 178 | `css` | readers |  | imports `computed`, `values` |
| `readposition` | 139 | `css` | readers |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `readrest` | 173 | `css` | readers |  | imports `computed`, `values` |
| `readscrollbar` | 32 | `css` | readers |  | imports `values` |
| `readshadow` | 48 | `css` | readers |  | → `ember/internal`: colourvalue, familyvalues; imports `values` |
| `readshape` | 617 | `css` | readers |  | imports `computed`, `outline`, `values` |
| `readshapecommands` | 259 | `css` | readers |  | imports `computed`, `values` |
| `readsnap` | 45 | `css` | readers |  | imports `computed`, `values` |
| `readtext` | 130 | `css` | readers |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `readtimes` | 193 | `css` | readers |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `readtracks` | 177 | `css` | readers |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `readtransform` | 88 | `css` | readers |  | → `ember/internal`: familyvalues; imports `values` |
| `readwhitespace` | 29 | `css` | readers |  | imports `computed` |
| `refusedtext` | 73 | `css` | token-free |  | → `ember/internal`: familyvalues, imagevalue; imports `computed`, `rules`, `values` |
| `refusedvalue` | 348 | `ember/internal` | token-free |  |  |
| `registered` | 92 | `ember/internal` | token-free |  |  |
| `registeredmove` | 25 | `css` | token-free |  | methods of `registry`; → `ember/internal`: custommove; imports `computed` |
| `relativespecified` | 72 | `css` | readers |  | imports `values` |
| `resolve` | 65 | `ember/internal` | token-free |  |  |
| `resolveelement` | 386 | `ember/internal` | token-free |  |  |
| `resolvefilter` | 63 | `ember/internal` | token-free |  |  |
| `resolvelength` | 91 | `ember/internal` | token-free |  |  |
| `resolveshadow` | 45 | `ember/internal` | token-free |  |  |
| `resolveshape` | 223 | `ember/internal` | token-free |  | → `css`: clipref, readlength |
| `resolvetracks` | 81 | `ember/internal` | token-free |  |  |
| `resolvetransform` | 176 | `ember/internal` | token-free |  |  |
| `restfamily` | 293 | `ember/internal` | token-free |  |  |
| `restyler` | 681 | `ember/internal` | token-free |  | → `css`: media; → `ui/style`: declaration, sheet |
| `restylereach` | 280 | `ember/internal` | token-free |  | → `ui/style`: sheet |
| `rotate3d` | 143 | `ember/internal` | token-free |  |  |
| `rulefamily` | 255 | `ember/internal` | token-free |  |  |
| `ruleinsets` | 140 | `css` | both |  | imports `computed` |
| `rulelists` | 168 | `css` | both |  | → `ember/internal`: measures; imports `computed`, `values` |
| `ruletext` | 44 | `css` | token-free |  | imports `rules`, `selectors` |
| `runningtransitions` | 68 | `ember/internal` | token-free |  |  |
| `scheme` | 158 | `css` | readers |  | imports `computed`, `values` |
| `scripted` | 102 | `ember/internal` | token-free |  | → `ui/style`: declaration |
| `scripttext` | 106 | `css` | token-free |  | imports `computed` |
| `scrollbar` | 204 | `ember/internal` | token-free |  | → `ui/style`: declaration |
| `scrollbarfamily` | 53 | `ember/internal` | token-free |  |  |
| `scrollstate` | 75 | `css` | readers |  | imports `conditions` |
| `selector` | 852 | `css` | readers | 2 of 46 | imports `rules`, `selectors` |
| `settledshares` | 51 | `ember/internal` | token-free |  | → `ui/style`: declaration |
| `shapefunc` | 131 | `css` | token-free |  | imports `computed` |
| `shapemoving` | 187 | `ember/internal` | token-free |  |  |
| `shapeoutside` | 55 | `css` | both |  | imports `computed`, `values` |
| `shapespecified` | 278 | `css` | readers |  |  |
| `shapingfeatures` | 105 | `ember/internal` | token-free |  |  |
| `sheet` | 11 | `ui/style` | token-free |  |  |
| `sheetchange` | 239 | `ember/internal` | token-free |  | → `ui/style`: sheet; → `ui/selector`: selector |
| `sheetof` | 97 | `ember/internal` | token-free |  |  |
| `sheettext` | 318 | `css` | token-free |  | imports `conditions`, `rules` |
| `shorthandtext` | 109 | `css` | token-free |  | → `ember/internal`: propertytables; imports `dom`, `properties` |
| `shorthandtext_grid` | 250 | `css` | token-free |  | → `ember/internal`: propertytables |
| `sizes` | 102 | `ui/media` | readers | 3 of 8 | → `css`: media, values |
| `sizetext` | 32 | `css` | token-free |  | imports `computed` |
| `snap` | 19 | `css` | token-free |  | imports `computed` |
| `snapfamily` | 86 | `ember/internal` | token-free |  |  |
| `spacingmoving` | 30 | `css` | token-free |  | imports `computed` |
| `specified_align` | 49 | `css` | readers |  | → `ember/internal`: propertytables |
| `specified_anchor` | 35 | `css` | readers |  |  |
| `specified_fonts` | 4 | `css` | token-free |  |  |
| `specified_gaprules` | 94 | `css` | readers |  | → `ember/internal`: propertytables |
| `specified_gridflex` | 262 | `css` | readers |  | → `ember/internal`: propertytables |
| `specified_gridtemplate` | 128 | `css` | readers |  |  |
| `specifiedcolours` | 123 | `css` | readers |  | imports `values` |
| `specifiedmath` | 642 | `css` | readers |  | imports `computed` |
| `specifiedmix` | 107 | `css` | readers |  |  |
| `styleattribute` | 17 | `ember/internal` | token-free |  | → `ui/style`: declaration |
| `stylecache` | 330 | `ember/internal` | token-free |  |  |
| `stylerange` | 229 | `css` | readers |  | imports `computed`, `values` |
| `subcache` | 96 | `ember/internal` | token-free |  | → `ui/style`: declaration |
| `substitute` | 408 | `css` | readers |  | → `ember/internal`: propertytables, randomnumber |
| `symbols` | 82 | `css` | readers |  | imports `computed`, `counterstyles` |
| `systemfonts` | 68 | `css` | readers |  |  |
| `taint` | 92 | `css` | readers |  |  |
| `textdeclared` | 134 | `css` | token-free |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `textfamily` | 279 | `ember/internal` | token-free |  |  |
| `textindent` | 91 | `css` | both |  | imports `computed` |
| `textmoving` | 40 | `css` | token-free |  | imports `computed` |
| `textshadow` | 24 | `css` | token-free |  | imports `computed` |
| `texttransform` | 84 | `css` | both |  | imports `computed` |
| `textwrap` | 92 | `css` | readers |  | imports `computed` |
| `timesfamily` | 145 | `ember/internal` | token-free |  | → `ui/style`: declaration |
| `timestext` | 61 | `css` | token-free |  | imports `computed` |
| `token` | 514 | `css` | readers |  | imports `rules` |
| `toplayer` | 45 | `ember/internal` | token-free |  |  |
| `tracksmoving` | 139 | `css` | token-free |  | imports `computed` |
| `transform3d` | 123 | `ember/internal` | token-free |  |  |
| `transformlist` | 64 | `css` | token-free |  | imports `computed` |
| `transitionevents` | 82 | `ember/internal` | token-free |  |  |
| `transitions` | 1287 | `ember/internal` | token-free |  |  |
| `tryfallbacks` | 93 | `ember/internal` | token-free |  | → `ui/style`: declaration |
| `typedhints` | 200 | `ember/internal` | token-free |  | → `ui/style`: declaration, sheet |
| `typedtext` | 680 | `css` | token-free |  | → `ember/internal`: colourexpr, colourvalue, familyvalues, imagevalue; imports `computed`, `values` |
| `unmatrix` | 242 | `ember/internal` | token-free |  |  |
| `urlmodifiers` | 86 | `css` | readers |  |  |
| `urlparam` | 100 | `css` | readers |  |  |
| `valuelength` | 46 | `css` | readers |  |  |
| `values` | 347 | `css` | readers |  | imports `computed`, `values` |
| `variant` | 154 | `css` | readers |  | imports `computed` |
| `varscache` | 146 | `ember/internal` | token-free |  | → `ui/style`: declaration |
| `vendors` | 395 | `css` | readers |  |  |
| `warning` | 24 | `ember/internal` | token-free |  |  |
| `webkitmask` | 201 | `css` | readers |  | imports `computed` |
| `whitespacefamily` | 85 | `ember/internal` | token-free |  |  |
| `whitespacetrim` | 180 | `css` | both |  | imports `computed` |
| `words` | 131 | `css` | readers |  | imports `computed` |
| `zindexmoving` | 19 | `css` | token-free |  | imports `computed` |

<!-- end -->

## The property table

Each entry of `props`, by what builds it, under the file of the function that reads its value; one that reads in place is under the file it is written in. An entry with readers in two files counts in both, one written in a loop counts once.

<!-- cssmap: rows -->

| File of the reader | Entries, by what builds them |
|---|---|

<!-- end -->

These entries set a flag beside their value, so one typed value has to stand for both. Those a builder makes do too, inside it, and the count below leaves them out:

- `currentField`, for `currentcolor`: `column-rule-color`, `row-rule-color`, `-webkit-text-stroke-color`, `text-decoration-color`, `text-emphasis-color`, `outline-color` and the four `border-*-color`.
- `autoColor`, for `auto`: `accent-color`, `caret-color`.
- `templateTracks`, for `subgrid`: `grid-template-columns`, `grid-template-rows`.

`list-style-image` sets two values and no flag.

<!-- cssmap: flags -->

0 of 0 entries: .

<!-- end -->

## The names others use

A method goes with its type and is not listed. The game uses none.

<!-- cssmap: names -->

| Name | Goes to | Named by |
|---|---|---|
| `Agent` | `css` | `css`, `light/internal/devtools/inspector` |
| `AnimationCancel` | `ember/internal` | `ui` |
| `AnimationEnd` | `ember/internal` | `ui` |
| `AnimationIteration` | `ember/internal` | `ui` |
| `AnimationStart` | `ember/internal` | `ui` |
| `Author` | `css` | `css`, `light/internal/devtools/inspector` |
| `Browser` | `css` | `css`, `light/internal/dom`, `ui` |
| `BrowserDefault` | `css` | `ui/export` |
| `Declaration` | `ui/style` | `css` |
| `Declared` | `css` | `css` |
| `DeclaredLonghands` | `css` | `css` |
| `DeclaredOf` | `css` | `css` |
| `Decode` | `css` | `ui`, `ui/internal/reftest` |
| `Default` | `css` | `ui/export` |
| `DefineProperty` | `ui/style` | `ui` |
| `FontFaceRanks` | `ember/internal` | `ui` |
| `FontFamily` | `css` | `css` |
| `From` | `css` | `ui` |
| `Hint` | `css` | `css`, `light/internal/devtools/inspector` |
| `Imports` | `css` | `ui` |
| `Inline` | `css` | `css`, `light/internal/devtools/inspector` |
| `Inspect` | `css` | `ui` |
| `Join` | `css` | `ui` |
| `Load` | `css` | `ui` |
| `Longhand` | `css` | `css` |
| `LonghandsOf` | `css` | `css` |
| `Match` | `css` | `css`, `light/internal/devtools/inspector`, `ui` |
| `MatchedDeclaration` | `css` | `css` |
| `Media` | `css` | `css`, `ui`, `ui/internal/chrome` |
| `MediaQueries` | `ui/media` | `css` |
| `NewTransitions` | `ember/internal` | `ui` |
| `Origin` | `css` | `css` |
| `OwnText` | `css` | `ui/export` |
| `Parse` | `css` | `css`, `light/internal/dom`, `ui`, `ui/internal/sheettest` |
| `ParseInline` | `css` | `css`, `light/internal/dom`, `ui/kit` |
| `ParseMediaQueries` | `css` | `css` |
| `ParseOption` | `css` | `css`, `ui` |
| `ParseRules` | `css` | `ui` |
| `ParseSelectors` | `css` | `css`, `light/internal/dom` |
| `ParseSizes` | `css` | `css` |
| `Prepare` | `ember/internal` | `ui` |
| `Property` | `css` | `css`, `ui` |
| `PropertyDefinition` | `ui/style` | `css`, `ui` |
| `Refused` | `css` | `ui` |
| `RefusedText` | `css` | `css` |
| `RuleText` | `css` | `ui/internal/sheettest`, `ui/kit` |
| `RuleWritten` | `css` | `ui` |
| `RunningTransition` | `ember/internal` | `ui` |
| `ScriptKeyframe` | `css` | `css` |
| `ScriptTiming` | `css` | `css` |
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
| `TypedKeyframes` | `css` | `css` |
| `TypedTiming` | `css` | `css` |
| `Warning` | `ember/internal` | `css`, `ui` |
| `WithImports` | `css` | `ui` |

Named by nobody outside `ui/css`, tests apart: `AnimationEvent`, `AnimationEventKind`, `AtKeyword`, `BadString`, `BadURL`, `CDC`, `CDO`, `Colon`, `Color`, `Comma`, `Component`, `Compute`, `Delim`, `Dim`, `Dimension`, `EOF`, `Element`, `Function`, `Hash`, `Ident`, `Import`, `Inspector`, `Kind`, `LBrace`, `LBracket`, `LParen`, `Number`, `Percentage`, `Pos`, `RBrace`, `RBracket`, `RParen`, `Resolve`, `RuleSource`, `SelectorError`, `Semicolon`, `SheetOf`, `Sizes`, `Specificity`, `Specified`, `String`, `Token`, `Tokenize`, `TransitionEvent`, `TransitionEventKind`, `URL`, `Units`, `Whitespace`, `WholeCounterStyles`, `WholeFocus`, `WholeFonts`, `WholeMedia`, `WholeMediaRead`, `WholePreferences`, `WholeProperty`, `WholeScale`, `WholeSheets`, `WholeTitleBar`, `WholeUnsaid`, `WholeViewport`.

<!-- end -->

## The files that can go today

All they hold goes to one home that may take it, and so does all they name.

<!-- cssmap: ready -->

`attributenamed.go`, `colourexpr.go`, `colourvalue.go`, `custommove.go`, `customvalue.go`, `decode.go`, `familyvalues.go`, `imagevalue.go`, `keywords.go`, `pathshape.go`, `propertynames.go`, `propertytables.go`, `randomnumber.go`, `refusedvalue.go`, `shapingfeatures.go`, `sheet.go`, `warning.go`

<!-- end -->

## The cycles to break first

A knot is a group of declarations that name each other in a circle, a type and its methods being one: none can leave without the rest. These cross homes, so the cut waits for them. The last column gives, in order, the types whose methods should become functions, or go to a second type, and the size of the largest knot after each.

<!-- cssmap: knots -->

| Declarations | Files | Homes | Types to part from their methods, and the largest knot then left |
|---|---|---|---|
| 222 | `colourread`, `container`, `counterstyle`, `customproperties`, `cycles`, `declaration`, `definitions`, `expand` and 31 more | `css` 210, `ember/internal` 3, `ui/style` 9 | `parser` 107, `reader` 72, `language` 51, `draft` 46 |
| 18 | `computedmath`, `declaredtokens`, `inspect`, `positiontry`, `random` | `css` 16, `ember/internal` 2 | `readBack` 2 |

<!-- end -->

The files that reach each other, whatever their homes:

<!-- cssmap: tangles -->

| Files | Which |
|---|---|
| 252 | `agentsheets`, `align`, `alignfamily`, `ancestors`, `anchor`, `anchorarea`, `anchormoving`, `anchorprops` and 244 more |

<!-- end -->

## The cut sets

Once the crossings above are gone, these are the files of each home that still need each other and so move in one step. A file that goes alone can move after what it names.

<!-- cssmap: sets -->

| Home | Files that go together | Files that go alone |
|---|---|---|
| `css` | **153**: align, anchor, anchorarea, anchorprops, anplusb, aspectratio, backgroundposition, bordershape, calcsize, clip, clipmargin, clippath, clipref, colorlayers, colors, colourread, computedmath, computedvalue, container, containintrinsic, containment, content, contentdeclared, contrastcolor, cornershape, cornershorthands, counterstyle, crossfade, cssom, cursor, customproperties, declaration, declared, declaredtokens, decoration, deferredcolour, definitions, discretemoving, elementunits, emphasis, expand, families, features, flexwrap, fontface, fontpalette, fontsizeadjust, fontstyle, fontsynthesis, function, gaprules, gradient, gradientmethod, grammar, gridareas, gridlanes, gridtemplatedeclared, hyphenation, imagedeclared, imagefunction, imagetext, import, initialletter, inspect, join, justification, language, languageprop, languageprops, late, laterandom, lateshorthand, latewhole, layerslanguage, layerstext, legacygradient, matched, math, media, motion, movingcolours, nesting, objectviewbox, palettemix, parse, parsescope, pseudoselector, radius, random, readalign, readborders, readcontent, readdisplay, readelement, reader, readfilter, readimage, readimagerepeat, readimageslice, readlayers, readlength, readnames, readoffsets, readposition, readrest, readscrollbar, readshadow, readshape, readshapecommands, readsnap, readtext, readtimes, readtracks, readtransform, readwhitespace, relativespecified, ruleinsets, rulelists, ruletext, scheme, scrollstate, selector, shapefunc, shapeoutside, sheettext, shorthandtext, shorthandtext_grid, specified_anchor, specified_gridflex, specifiedcolours, specifiedmath, specifiedmix, stylerange, substitute, symbols, systemfonts, taint, textdeclared, textindent, textmoving, texttransform, textwrap, timestext, typedtext, urlmodifiers, urlparam, valuelength, values, variant, vendors, webkitmask, whitespacetrim, words | agenttext, anchormoving, backgrounddeclared, baselines, borderimage, bordershorthand, boxshadow, calcsizemoving, clipmask, columnwrap, contentvisibility, customvalue, decode, filtertext, flexmoving, fontmoving, fontshorthand, fontstretch, fontvariations, fontweight, gapmoving, imagelanguage, individualtransforms, inheritedcustoms, interactivity, keywords, maskborder, moving, movingborders, movingimages, movingoutline, opticalsizing, origins, overlay, properties, pseudo, refusedtext, registeredmove, scripttext, shapespecified, sizetext, snap, spacingmoving, specified_align, specified_fonts, specified_gaprules, specified_gridtemplate, textshadow, token, tracksmoving, transformlist, zindexmoving |
| `ember/internal` | **87**: alignfamily, animations, answers, applydeclaration, borderimagefamily, bordersides, cascade, colourfamily, compute, conditionreader, containerstate, contentfamily, controlparts, cornerfamily, counters, counterstyleset, customsplug, described, displayfamily, drawndecorations, dropcap, elementasked, elementcontext, elementfamily, elementmeasure, elementread, engineprop, engineprops, finishstyle, firsts, flagged, generated, gradientdraw, gridtemplatefamily, imageelement, imagefamily, imagesourcefamily, inspection, interpolate, interpolateshapes, interpolatesizes, interpolatetext, keywordfamily, layered, layersfamily, lengthfamily, linebreak, measures, mediarules, namesfamily, pathdata, plainfamily, positionfamily, registered, resolveelement, resolvefilter, resolvelength, resolveshadow, resolveshape, resolvetracks, resolvetransform, restfamily, restyler, restylereach, rotate3d, rulefamily, runningtransitions, scripted, scrollbar, scrollbarfamily, settledshares, shapemoving, sheetchange, snapfamily, stylecache, subcache, textfamily, timesfamily, toplayer, transform3d, transitionevents, transitions, tryfallbacks, typedhints, unmatrix, varscache, whitespacefamily | agentsheets, ancestors, attributenamed, colourexpr, colourvalue, custommove, cycles, familyvalues, fontfacerules, imagevalue, pathshape, positiontry, propertynames, propertytables, randomnumber, refusedvalue, resolve, shapingfeatures, sheetof, styleattribute, warning |
| `ui/style` |  | property, sheet |
| `ui/selector` |  |  |
| `ui/media` |  | sizes |
| `ui/font` |  |  |
| `html` |  |  |

<!-- end -->
