# What holds ui/css together

Status: **measured** ([ember#888](https://github.com/lantervale/ember/issues/888), part of [ember#867](https://github.com/lantervale/ember/issues/867)), on ember main `186c0e23`, with the selectors moved out ([ember#892](https://github.com/lantervale/ember/issues/892)), and light's main beside it, 24 December 2026, after S6 ([ember#1239](https://github.com/lantervale/ember/pull/1239)): the style engine is `ember/internal/cascade` and `ui/css` is the language. The tables are facts of that day; the homes are those of [decision 0299](../99-decisions/0299-the-stylesheet-language-becomes-optional.md).

`tools/cssmap` reads the syntax and the types of `ui/css`, tests apart, and writes every table of this page. **doc-writer runs it, with each update of the diagrams. No other pull request changes this page**, which may be behind `main` until then: nothing compares the two.

```sh
go run ./tools/cssmap -w -users light=../light
```

The home of each file is a table by hand, `tools/cssmap/homes.go`: a file is listed where most of it goes. Whatever names `Token` or `Component` goes to `css`, from any file. **A pull request that adds, renames or removes a file of `ui/css` places it in that table itself, and a test fails when a file has none** (ember#1229); doc-writer corrects a home placed wrong, which the test cannot see. To see today's numbers without writing them, run the command without `-w`.

## What it says

- **The engine has left.** Since S6 the style engine and the animation engine are `ember/internal/cascade`, 100 files, each under its old name. `ui/css` is the language: the tables below measure what is left of it, and its `engine.go` passes 35 names of the engine on until the cut, so that light and the game compile unchanged.
- **The language names the engine through one contract.** Decision 0301 lists 38 names (51 as the tool counts them, an interface's methods included), a test holds the list to the record, and a second one fails when the language names anything else of the engine. The section *What the language takes of the engine* counts them.
- **The language imports what it shares.** `css` is outside `ui`, so it cannot see `ui/internal`; it sees `ember/internal`, where the thirteen packages the engine and the language share now live, and most of its files import `ember/internal/computed` for the computed style.
- **The selectors have left, and so have the rules.** Their types and their matching are in `ember/internal/selectors` and `ember/internal/rules`; `ui/css` keeps their parser and their CSSOM text.

## The files by home

Token-free is the guard's list (`withoutcss_test.go`). Of the others, *readers* never name the engine (`Computed`, `Node`, `ctx`, `measures`, `restyler`, `Transitions`), *engine, token leak* name it in every declaration that holds a token, and *both* are phase 3's splits.

<!-- cssmap: homes -->

| Home | Files | Lines | Token-free | Readers | Engine, token leak | Both |
|---|---|---|---|---|---|---|
| `css` | 208 | 35091 | 63 | 116 | 0 | 29 |
| `ember/internal` | 3 | 202 | 3 | 0 | 0 | 0 |
| `ui/style` | 0 | 0 | 0 | 0 | 0 | 0 |
| `ui/selector` | 0 | 0 | 0 | 0 | 0 | 0 |
| `ui/media` | 0 | 0 | 0 | 0 | 0 | 0 |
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
| `ember/internal` | `ui/style` | no | 12 | `Sheet` |
| `css` | `ui/style` | yes | 79 | `Declaration`, `Sheet`, `PropertyDefinition` |
| `css` | `ui/selector` | yes | 13 | `Selector` |

<!-- end -->

## What the language takes of the engine

The names of the engine that the language's declarations use; the constants are left out, as in the crossings table, and counted under it. Decision 0301 keeps some after the cut, the contract between the two halves: the questions a value asks of its element, one element read back, the plugs and what they answer. The list is `tools/cssmap/contract.go`, held to the record by a test, so a name joins it only with the record. The second row is the one that must reach zero before the cut; `go run ./tools/cssmap -contract` prints this table alone.

<!-- cssmap: contract -->

| Names of the engine the language uses | Names | Uses | The most used first |
|---|---|---|---|
| The contract of 0301 | 51 | 102 | `ImageElement`, `Answers`, `Answers.Units`, `ElementRead`, `ElementRead.Units`, `StyledElement.Styled`, `Answers.IsRoot`, `Answers.Registered` and 43 more |
| **To reach zero before the cut** | 0 | 0 |  |
| Files homes.go does not place, left out of both rows | 0 |  |  |

Constants are left out, as in the crossings table: 0, named 0 times.

Nothing is left to move.

<!-- end -->

## Each file

*Leaves it* counts the declarations that go to another home than the file's: those that hold a token in a file of the engine, and the few 0299 names. *What stops the rest* tells, for those that stay, the types whose methods would part from them, the files they name in a home theirs may not import, and the internal packages a home outside `ui` cannot.

<!-- cssmap: files -->

| File | Lines | Goes to | Holds | Leaves it | What stops the rest |
|---|---|---|---|---|---|
| `agentsheets` | 104 | `ember/internal` | token-free |  | → `ui/style`: sheet |
| `align` | 201 | `css` | readers |  | imports `computed`, `properties` |
| `anchor` | 99 | `css` | readers |  | imports `computed`, `values` |
| `anchorarea` | 222 | `css` | readers |  |  |
| `anchormoving` | 170 | `css` | both |  | imports `computed` |
| `anchorprops` | 168 | `css` | readers |  | imports `computed`, `values` |
| `anplusb` | 98 | `css` | readers |  |  |
| `aspectratio` | 62 | `css` | both |  | imports `computed` |
| `backgrounddeclared` | 159 | `css` | token-free |  | imports `computed` |
| `backgroundposition` | 115 | `css` | both |  | imports `computed` |
| `baselines` | 33 | `css` | token-free |  | imports `computed` |
| `borderimage` | 25 | `css` | token-free |  | imports `computed` |
| `bordershape` | 70 | `css` | both |  | imports `computed`, `values` |
| `bordershorthand` | 78 | `css` | token-free |  | imports `computed`, `properties` |
| `boxshadow` | 32 | `css` | token-free |  | imports `computed` |
| `calcsize` | 153 | `css` | readers |  | imports `computed`, `values` |
| `calcsizemoving` | 36 | `css` | token-free |  | imports `computed` |
| `clip` | 46 | `css` | readers |  | imports `values` |
| `clipmargin` | 96 | `css` | both |  | imports `computed` |
| `clipmask` | 85 | `css` | token-free |  | imports `computed` |
| `clippath` | 209 | `css` | both |  | imports `computed`, `values` |
| `colorlayers` | 33 | `css` | readers |  | imports `blend` |
| `colors` | 275 | `css` | readers |  | imports `values` |
| `colourread` | 535 | `css` | readers |  | imports `values` |
| `columnwrap` | 21 | `css` | token-free |  | imports `computed` |
| `computedmath` | 215 | `css` | both |  | imports `cascade`, `computed`, `values` |
| `computedvalue` | 205 | `css` | token-free |  | imports `cascade`, `computed`, `properties`, `selectors` |
| `container` | 124 | `css` | readers |  | imports `conditions`, `values` |
| `containintrinsic` | 88 | `css` | both |  | imports `computed` |
| `containment` | 129 | `css` | both |  | imports `computed` |
| `content` | 164 | `css` | readers |  | imports `computed` |
| `contentdeclared` | 112 | `css` | token-free |  | imports `computed`, `values` |
| `contentvisibility` | 27 | `css` | token-free |  | imports `computed` |
| `contrastcolor` | 26 | `css` | readers |  |  |
| `cornershape` | 144 | `css` | both |  | imports `computed`, `values` |
| `cornershorthands` | 233 | `css` | readers |  | imports `properties` |
| `counterstyle` | 327 | `css` | readers |  | imports `computed`, `counterstyles`, `rules`, `values` |
| `crossfade` | 86 | `css` | readers |  | imports `values` |
| `cssom` | 179 | `css` | readers |  | imports `computed`, `properties`, `rules` |
| `cursor` | 99 | `css` | readers |  |  |
| `customproperties` | 189 | `css` | readers |  | imports `cascade`, `computed`, `rules` |
| `customtokens` | 98 | `css` | readers |  |  |
| `customvalue` | 15 | `css` | token-free |  |  |
| `cycles` | 88 | `css` | readers |  | imports `cascade`, `computed` |
| `declaration` | 318 | `css` | readers | 1 of 24 | imports `properties`, `rules` |
| `declared` | 615 | `css` | readers |  | imports `computed`, `properties`, `rules`, `selectors`, `values` |
| `declaredtokens` | 119 | `css` | readers |  | imports `cascade`, `properties`, `rules` |
| `decode` | 81 | `css` | token-free |  |  |
| `decoration` | 137 | `css` | readers |  | imports `computed` |
| `deferredcolour` | 333 | `css` | readers |  | imports `computed`, `values` |
| `definitions` | 104 | `css` | token-free |  | imports `conditions`, `rules` |
| `discretemoving` | 188 | `css` | token-free |  | imports `computed` |
| `elementunits` | 36 | `css` | readers |  | imports `values` |
| `emphasis` | 143 | `css` | both |  | imports `computed`, `values` |
| `engine` | 90 | `ember/internal` | token-free |  | → `ui/style`: sheet |
| `expand` | 917 | `css` | readers |  | imports `computed`, `properties` |
| `families` | 33 | `css` | readers |  | imports `computed` |
| `features` | 54 | `css` | readers |  | imports `computed`, `fontfaces` |
| `filtertext` | 76 | `css` | token-free |  | imports `computed` |
| `flexmoving` | 32 | `css` | token-free |  | imports `computed` |
| `flexwrap` | 106 | `css` | readers |  | imports `computed` |
| `fontface` | 419 | `css` | readers |  | imports `computed`, `fontfaces`, `rules` |
| `fontmoving` | 48 | `css` | token-free |  | imports `computed` |
| `fontpalette` | 152 | `css` | readers |  | imports `computed`, `fontfaces`, `rules` |
| `fontshorthand` | 117 | `css` | readers |  | imports `computed` |
| `fontsizeadjust` | 86 | `css` | both |  | imports `computed` |
| `fontstretch` | 14 | `css` | token-free |  | imports `computed` |
| `fontstyle` | 78 | `css` | both |  | imports `computed`, `values` |
| `fontsynthesis` | 127 | `css` | both |  | imports `computed` |
| `fontvariations` | 25 | `css` | token-free |  | imports `computed` |
| `fontweight` | 12 | `css` | token-free |  | imports `computed` |
| `function` | 386 | `css` | readers |  | imports `cascade`, `conditions` |
| `gapmoving` | 28 | `css` | token-free |  | imports `computed` |
| `gaprules` | 234 | `css` | readers |  | imports `computed` |
| `gradient` | 284 | `css` | readers |  | imports `computed`, `values` |
| `gradientmethod` | 209 | `css` | readers |  | imports `computed`, `values` |
| `grammar` | 1674 | `css` | readers |  | imports `computed`, `properties`, `values` |
| `gridareas` | 273 | `css` | readers |  | imports `computed` |
| `gridlanes` | 93 | `css` | both |  | imports `computed` |
| `gridtemplatedeclared` | 102 | `css` | token-free |  | imports `computed`, `values` |
| `hyphenation` | 78 | `css` | both |  | imports `computed` |
| `imagedeclared` | 93 | `css` | token-free |  | imports `computed`, `values` |
| `imagefunction` | 112 | `css` | readers |  | imports `computed` |
| `imagelanguage` | 17 | `css` | token-free |  | imports `cascade`, `values` |
| `imagetext` | 363 | `css` | token-free |  | imports `cascade`, `computed`, `rules`, `values` |
| `import` | 266 | `css` | readers |  | imports `rules` |
| `individualtransforms` | 80 | `css` | token-free |  | imports `computed` |
| `inheritedcustoms` | 37 | `css` | token-free |  | imports `computed` |
| `initialletter` | 42 | `css` | readers |  | imports `computed` |
| `inspect` | 503 | `css` | both |  | imports `cascade`, `computed`, `properties`, `rules`, `values` |
| `interactivity` | 18 | `css` | token-free |  | imports `computed` |
| `join` | 253 | `css` | readers |  | imports `conditions`, `rules` |
| `justification` | 34 | `css` | both |  | imports `computed` |
| `keywords` | 137 | `css` | token-free |  | imports `computed`, `rules`, `values` |
| `language` | 174 | `css` | readers |  |  |
| `languageprop` | 55 | `css` | readers |  |  |
| `languageprops` | 629 | `css` | readers |  | imports `computed`, `properties`, `values` |
| `late` | 377 | `css` | readers |  | imports `computed`, `rules` |
| `laterandom` | 110 | `css` | readers |  | imports `rules`, `values` |
| `lateshorthand` | 80 | `css` | readers |  | imports `cascade`, `properties`, `rules` |
| `latewhole` | 53 | `css` | readers |  | imports `cascade`, `rules` |
| `layerslanguage` | 50 | `css` | readers |  |  |
| `layerstext` | 77 | `css` | token-free |  | imports `computed`, `values` |
| `legacygradient` | 128 | `css` | readers |  |  |
| `maskborder` | 122 | `css` | token-free |  | imports `computed` |
| `matched` | 178 | `css` | token-free |  | imports `cascade`, `conditions`, `properties`, `rules` |
| `math` | 439 | `css` | readers |  | imports `computed`, `values` |
| `media` | 494 | `css` | readers |  | imports `conditions`, `values` |
| `motion` | 149 | `css` | both |  | imports `computed`, `values` |
| `moving` | 116 | `css` | token-free |  | imports `computed` |
| `movingborders` | 49 | `css` | token-free |  | imports `computed` |
| `movingcolours` | 91 | `css` | token-free |  | imports `computed`, `values` |
| `movingimages` | 33 | `css` | token-free |  | imports `computed` |
| `movingoutline` | 15 | `css` | token-free |  | imports `computed` |
| `nesting` | 153 | `css` | readers |  | imports `selectors` |
| `objectviewbox` | 78 | `css` | both |  | imports `computed`, `values` |
| `opticalsizing` | 14 | `css` | token-free |  | imports `computed` |
| `origins` | 36 | `css` | token-free |  | imports `computed` |
| `outlineshorthand` | 23 | `css` | token-free |  | imports `properties` |
| `overlay` | 14 | `css` | token-free |  | imports `computed` |
| `palettemix` | 262 | `css` | both |  | imports `computed`, `values` |
| `parse` | 1151 | `css` | readers |  | imports `cascade`, `computed`, `conditions`, `fontfaces`, `properties`, `rules`, `selectors` |
| `parsescope` | 79 | `css` | readers |  | imports `rules`, `selectors` |
| `positiontry` | 188 | `css` | readers |  | imports `cascade`, `computed`, `properties`, `rules` |
| `properties` | 54 | `css` | token-free |  | imports `computed`, `properties` |
| `property` | 843 | `css` | both | 1 of 43 | imports `cascade`, `computed`, `conditions`, `values` |
| `pseudoselector` | 187 | `css` | readers |  | imports `properties`, `selectors` |
| `radius` | 131 | `css` | readers |  | imports `computed`, `properties` |
| `random` | 554 | `css` | readers |  | imports `cascade`, `selectors`, `values` |
| `readalign` | 42 | `css` | readers |  | imports `computed` |
| `readborders` | 17 | `css` | readers |  | imports `values` |
| `readcontent` | 129 | `css` | readers |  | imports `computed`, `values` |
| `readdisplay` | 65 | `css` | readers |  | imports `computed`, `values` |
| `readelement` | 319 | `css` | readers |  | imports `values` |
| `reader` | 204 | `css` | readers |  | imports `cascade` |
| `readfilter` | 69 | `css` | readers |  | imports `computed`, `values` |
| `readimage` | 275 | `css` | readers |  | imports `computed`, `values` |
| `readimagerepeat` | 24 | `css` | readers |  | imports `computed` |
| `readimageslice` | 52 | `css` | readers |  | imports `computed`, `values` |
| `readlayers` | 136 | `css` | readers |  | imports `computed`, `values` |
| `readlength` | 83 | `css` | readers |  | imports `computed`, `values` |
| `readnames` | 77 | `css` | readers |  | imports `computed`, `values` |
| `readoffsets` | 178 | `css` | readers |  | imports `computed`, `values` |
| `readposition` | 140 | `css` | readers |  | imports `computed`, `values` |
| `readrest` | 173 | `css` | readers |  | imports `computed`, `values` |
| `readscrollbar` | 32 | `css` | readers |  | imports `values` |
| `readshadow` | 50 | `css` | readers |  | imports `values` |
| `readshape` | 629 | `css` | readers |  | imports `computed`, `outline`, `values` |
| `readshapecommands` | 259 | `css` | readers |  | imports `computed`, `values` |
| `readsnap` | 45 | `css` | readers |  | imports `computed`, `values` |
| `readtext` | 130 | `css` | readers |  | imports `computed`, `values` |
| `readtimes` | 194 | `css` | readers |  | imports `computed`, `values` |
| `readtracks` | 178 | `css` | readers |  | imports `computed`, `values` |
| `readtransform` | 92 | `css` | readers |  | imports `values` |
| `readwhitespace` | 29 | `css` | readers |  | imports `computed` |
| `refusedtext` | 73 | `css` | token-free |  | imports `computed`, `rules`, `values` |
| `registeredmove` | 25 | `css` | token-free |  | imports `computed` |
| `relativespecified` | 72 | `css` | readers |  | imports `values` |
| `ruleinsets` | 140 | `css` | both |  | imports `computed` |
| `rulelists` | 168 | `css` | both |  | imports `computed`, `values` |
| `ruletext` | 63 | `css` | token-free |  | imports `conditions`, `rules`, `selectors` |
| `scheme` | 158 | `css` | readers |  | imports `computed`, `values` |
| `scripttext` | 106 | `css` | token-free |  | imports `computed`, `rules` |
| `scrollstate` | 75 | `css` | readers |  | imports `conditions` |
| `selector` | 853 | `css` | readers | 2 of 46 | imports `properties`, `rules`, `selectors` |
| `shapefunc` | 131 | `css` | token-free |  | imports `computed` |
| `shapeoutside` | 55 | `css` | both |  | imports `computed`, `values` |
| `shapespecified` | 280 | `css` | readers |  | imports `computed` |
| `sheet` | 8 | `ember/internal` | token-free | 1 of 1 |  |
| `sheettext` | 318 | `css` | token-free |  | imports `conditions`, `rules` |
| `shorthandtext` | 113 | `css` | token-free |  | imports `cascade`, `computed`, `properties` |
| `shorthandtext_grid` | 253 | `css` | token-free |  | imports `computed`, `properties` |
| `sizes` | 102 | `css` | readers |  | imports `conditions`, `values` |
| `sizetext` | 32 | `css` | token-free |  | imports `computed` |
| `snap` | 19 | `css` | token-free |  | imports `computed` |
| `spacingmoving` | 30 | `css` | token-free |  | imports `computed` |
| `specified_align` | 53 | `css` | readers |  | imports `properties` |
| `specified_anchor` | 35 | `css` | readers |  |  |
| `specified_fonts` | 6 | `css` | token-free |  | imports `computed` |
| `specified_gaprules` | 99 | `css` | readers |  | imports `computed`, `properties` |
| `specified_gridflex` | 265 | `css` | readers |  | imports `computed`, `properties` |
| `specified_gridtemplate` | 132 | `css` | readers |  | imports `computed` |
| `specifiedcolours` | 125 | `css` | readers |  | imports `values` |
| `specifiedmath` | 642 | `css` | readers |  | imports `computed` |
| `specifiedmix` | 107 | `css` | readers |  |  |
| `stylerange` | 229 | `css` | readers |  | imports `cascade`, `computed`, `values` |
| `substitute` | 412 | `css` | readers |  | imports `cascade`, `computed`, `properties`, `rules`, `values` |
| `symbols` | 82 | `css` | readers |  | imports `computed`, `counterstyles` |
| `systemfonts` | 70 | `css` | readers |  | imports `computed` |
| `taint` | 92 | `css` | readers |  |  |
| `textdeclared` | 134 | `css` | token-free |  | imports `computed`, `values` |
| `textindent` | 91 | `css` | both |  | imports `computed` |
| `textmoving` | 40 | `css` | token-free |  | imports `computed` |
| `textshadow` | 24 | `css` | token-free |  | imports `computed` |
| `texttransform` | 84 | `css` | both |  | imports `computed` |
| `textwrap` | 92 | `css` | readers |  | imports `computed` |
| `timestext` | 61 | `css` | token-free |  | imports `computed` |
| `token` | 514 | `css` | readers |  | imports `rules` |
| `tracksmoving` | 139 | `css` | token-free |  | imports `computed` |
| `transformlist` | 64 | `css` | token-free |  | imports `computed` |
| `typedtext` | 680 | `css` | token-free |  | imports `computed`, `values` |
| `urlmodifiers` | 86 | `css` | readers |  |  |
| `urlparam` | 100 | `css` | readers |  |  |
| `valuelength` | 46 | `css` | readers |  |  |
| `values` | 345 | `css` | readers |  | imports `computed`, `values` |
| `variant` | 154 | `css` | readers |  | imports `computed` |
| `vendors` | 404 | `css` | readers |  | imports `properties` |
| `webkitmask` | 201 | `css` | readers |  | imports `computed` |
| `whitespacetrim` | 181 | `css` | both |  | imports `computed` |
| `words` | 155 | `css` | both |  | imports `computed` |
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
| `Declaration` | `ui/style` | `css` |
| `Declared` | `css` | `css` |
| `DeclaredLonghands` | `css` | `css` |
| `DeclaredOf` | `css` | `css` |
| `Decode` | `css` | `ui`, `ui/internal/reftest` |
| `DefineProperty` | `css` | `ui` |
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
| `MediaQueries` | `css` | `css` |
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
| `RulesText` | `css` | `ui/export` |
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
| `Warning` | `css` | `css` |
| `WithImports` | `css` | `ui` |

Named by nobody outside `ui/css`, tests apart: `AnimationEvent`, `AnimationEventKind`, `AtKeyword`, `BadString`, `BadURL`, `CDC`, `CDO`, `Colon`, `Color`, `Comma`, `Component`, `Compute`, `Delim`, `Dim`, `Dimension`, `EOF`, `Element`, `Function`, `Hash`, `Ident`, `Import`, `Inspector`, `Kind`, `LBrace`, `LBracket`, `LParen`, `Number`, `Percentage`, `Pos`, `RBrace`, `RBracket`, `RParen`, `Resolve`, `RuleSource`, `SelectorError`, `Semicolon`, `SheetOf`, `Sizes`, `Specificity`, `Specified`, `String`, `StyledElement`, `Token`, `Tokenize`, `TransitionEvent`, `TransitionEventKind`, `URL`, `Units`, `Whitespace`, `WholeCounterStyles`, `WholeFocus`, `WholeFonts`, `WholeMedia`, `WholeMediaRead`, `WholePreferences`, `WholeProperty`, `WholeScale`, `WholeSheets`, `WholeTitleBar`, `WholeUnsaid`, `WholeViewport`.

<!-- end -->

## The files that can go today

All they hold goes to one home that may take it, and so does all they name.

<!-- cssmap: ready -->

`customvalue.go`, `decode.go`

<!-- end -->

## The cycles to break first

A knot is a group of declarations that name each other in a circle, a type and its methods being one: none can leave without the rest. These cross homes, so the cut waits for them. The last column gives, in order, the types whose methods should become functions, or go to a second type, and the size of the largest knot after each.

<!-- cssmap: knots -->

| Declarations | Files | Homes | Types to part from their methods, and the largest knot then left |
|---|---|---|---|

<!-- end -->

The files that reach each other, whatever their homes:

<!-- cssmap: tangles -->

| Files | Which |
|---|---|
| 161 | `align`, `anchor`, `anchorarea`, `anchormoving`, `anchorprops`, `anplusb`, `aspectratio`, `backgroundposition` and 153 more |

<!-- end -->

## The cut sets

Once the crossings above are gone, these are the files of each home that still need each other and so move in one step. A file that goes alone can move after what it names.

<!-- cssmap: sets -->

| Home | Files that go together | Files that go alone |
|---|---|---|
| `css` | **158**: align, anchor, anchorarea, anchorprops, anplusb, aspectratio, backgroundposition, bordershape, calcsize, clip, clipmargin, clippath, colorlayers, colors, colourread, computedmath, computedvalue, container, containintrinsic, containment, content, contentdeclared, contrastcolor, cornershape, cornershorthands, counterstyle, crossfade, cssom, cursor, customproperties, customtokens, cycles, declaration, declared, declaredtokens, decoration, deferredcolour, definitions, discretemoving, elementunits, emphasis, expand, families, features, flexwrap, fontface, fontpalette, fontsizeadjust, fontstyle, fontsynthesis, function, gaprules, gradient, gradientmethod, grammar, gridareas, gridlanes, gridtemplatedeclared, hyphenation, imagedeclared, imagefunction, imagetext, import, inheritedcustoms, initialletter, inspect, join, justification, language, languageprop, languageprops, late, laterandom, lateshorthand, latewhole, layerslanguage, layerstext, legacygradient, matched, math, media, motion, movingcolours, nesting, objectviewbox, palettemix, parse, parsescope, positiontry, property, pseudoselector, radius, random, readalign, readborders, readcontent, readdisplay, readelement, reader, readfilter, readimage, readimagerepeat, readimageslice, readlayers, readlength, readnames, readoffsets, readposition, readrest, readscrollbar, readshadow, readshape, readshapecommands, readsnap, readtext, readtimes, readtracks, readtransform, readwhitespace, registeredmove, relativespecified, ruleinsets, rulelists, ruletext, scheme, scrollstate, selector, shapefunc, shapeoutside, sheettext, shorthandtext, shorthandtext_grid, specified_anchor, specified_gridflex, specifiedcolours, specifiedmath, specifiedmix, stylerange, substitute, symbols, systemfonts, taint, textdeclared, textindent, textmoving, texttransform, textwrap, timestext, typedtext, urlmodifiers, urlparam, valuelength, values, variant, vendors, webkitmask, whitespacetrim, words | anchormoving, backgrounddeclared, baselines, borderimage, bordershorthand, boxshadow, calcsizemoving, clipmask, columnwrap, contentvisibility, customvalue, decode, filtertext, flexmoving, fontmoving, fontshorthand, fontstretch, fontvariations, fontweight, gapmoving, imagelanguage, individualtransforms, interactivity, keywords, maskborder, moving, movingborders, movingimages, movingoutline, opticalsizing, origins, outlineshorthand, overlay, properties, refusedtext, scripttext, shapespecified, sizes, sizetext, snap, spacingmoving, specified_align, specified_fonts, specified_gaprules, specified_gridtemplate, textshadow, token, tracksmoving, transformlist, zindexmoving |
| `ember/internal` |  | agentsheets, engine, sheet |
| `ui/style` |  |  |
| `ui/selector` |  |  |
| `ui/media` |  |  |
| `ui/font` |  |  |
| `html` |  |  |

<!-- end -->
