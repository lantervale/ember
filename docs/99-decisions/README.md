# Decisions

The choices that shape ember, one short file each: what was decided, what else was possible, and what follows.

| # | Decision | Area |
|---|---|---|
| 0001 | [The server is authoritative](0001-the-server-is-authoritative.md) (superseded by 0266) | net |
| 0002 | [Fixed-step simulation with prediction](0002-fixed-step-simulation-with-prediction.md) (superseded by 0266) | net |
| 0003 | [Tests need no GPU and no real time](0003-tests-need-no-gpu-and-no-real-time.md) | core |
| 0004 | [Servers stay pure Go](0004-servers-stay-pure-go.md) (superseded by 0266) | core |
| 0005 | [Transports are pluggable, QUIC is opt-in](0005-transports-are-pluggable.md) (superseded by 0266) | net |
| 0006 | [The World is the centre](0006-the-world-is-the-centre.md) | core |
| 0007 | [Public APIs take functional options](0007-public-apis-take-functional-options.md) | api |
| 0008 | [Nothing is styled by default](0008-nothing-is-styled-by-default.md) | rendering |
| 0009 | [Third-party formats are read in pure Go](0009-third-party-formats-are-read-in-pure-go.md) | assets |
| 0010 | [Studio is the official tool](0010-studio-is-the-official-tool.md) (superseded by 0016) | tools |
| 0011 | [Scenes are glb files](0011-scenes-are-glb-files.md) | scenes |
| 0012 | [Nodes reuse the engine](0012-nodes-reuse-the-engine.md) | scenes |
| 0013 | [Every RPC uses Connect](0013-every-rpc-uses-connect.md) (superseded by 0265) | tools |
| 0014 | [The guide teaches by example](0014-the-guide-teaches-by-example.md) | docs |
| 0015 | [The engine exposes no resources](0015-the-engine-exposes-no-resources.md) | api |
| 0016 | [The editor and Studio are removed for now](0016-the-editor-and-studio-are-removed-for-now.md) | tools |
| 0017 | [UI is built on 2D](0017-ui-is-built-on-2d.md) | rendering |
| 0018 | [The 2D API follows a few rules](0018-the-2d-api-follows-a-few-rules.md) | api |
| 0019 | [Options read back and pair with setters](0019-options-read-back-and-pair-with-setters.md) | api |
| 0020 | [Sound is pure Go behind one device](0020-sound-is-pure-go-behind-one-device.md) | core |
| 0021 | [A 2D view resizes by its camera](0021-a-2d-view-resizes-by-the-camera.md) | rendering |
| 0022 | [A camera names the layers it draws](0022-a-camera-names-the-layers-it-draws.md) | rendering |
| 0023 | [Events wait for a fixed step](0023-events-wait-for-a-fixed-step.md) | core |
| 0024 | [A horde follows one flow field](0024-a-horde-follows-one-flow-field.md) | core |
| 0025 | [UI scales by subtree](0025-ui-scales-by-subtree.md) | rendering |
| 0026 | [Pads rumble through the platform's haptics](0026-pads-rumble-through-platform-haptics.md) | core |
| 0027 | [Focus captures only what ui reads](0027-focus-captures-only-what-ui-reads.md) | api |
| 0028 | [A soft crowd spreads by density](0028-a-soft-crowd-spreads-by-density.md) (superseded by 0074, then 0264) | core |
| 0029 | [A flat tile draws its ground](0029-a-flat-tile-draws-its-ground.md) (superseded by 0034) | rendering |
| 0030 | [Tiled flips are honoured](0030-tiled-flips-are-honoured.md) | assets |
| 0031 | [A batch draws several textures](0031-a-batch-draws-several-textures.md) | rendering |
| 0032 | [Lights see exact visibility polygons](0032-lights-see-exact-visibility-polygons.md) (superseded by 0037) | core |
| 0033 | [A pictured layer can draw at a lower resolution](0033-a-pictured-layer-can-draw-at-a-lower-resolution.md) | rendering |
| 0034 | [Every tile draws whole](0034-every-tile-draws-whole.md) | rendering |
| 0035 | [A tile collides by its shapes](0035-a-tile-collides-by-its-shapes.md) (superseded by 0036) | core |
| 0036 | [A solid tile blocks its cell for paths](0036-a-solid-tile-blocks-its-cell-for-paths.md) (superseded by 0040) | core |
| 0037 | [Lights read the light maps](0037-lights-read-the-light-maps.md) (superseded by 0042) | core |
| 0038 | [A flow field may build in the background, one call late](0038-a-flow-field-may-build-in-the-background.md) | core |
| 0039 | [ui styling: boxes, classes and a cascade](0039-ui-styling-boxes-classes-and-a-cascade.md) | api |
| 0040 | [Routing follows where a body fits, not whole solid tiles](0040-routing-follows-where-a-body-fits.md) | core |
| 0041 | [One renderer on WebGPU, through ember's own binding](0041-one-renderer-on-webgpu.md) | rendering |
| 0042 | [2D lights and shadows on the GPU](0042-2d-lights-and-shadows-on-the-gpu.md) | rendering |
| 0043 | [Standard tile properties, checked by the loader](0043-standard-tile-properties.md) | assets |
| 0044 | [Names made consistent](0044-names-made-consistent.md) | api |
| 0045 | [ShadedBy draws a light picture per set of groups](0045-shaded-by-draws-a-light-picture-per-set-of-groups.md) | rendering |
| 0046 | [Silhouettes are masks subtracted per light](0046-silhouettes-are-masks-subtracted-per-light.md) | rendering |
| 0047 | [Lights past a camera's budget fade out by priority, then distance](0047-lights-past-a-camera-budget-fade-out-by-priority-then-distance.md) | rendering |
| 0048 | [A light Affects layers through a picture per set of lights left out](0048-a-light-affects-layers-through-a-picture-per-set-of-lights-left-out.md) | rendering |
| 0049 | [UI is modern HTML elements and a CSS subset, written from Go](0049-ui-is-modern-html-elements-and-a-css-subset-written-from-go.md) | api |
| 0050 | [The renderer encodes with the exact sRGB curve and blends encoded](0050-the-renderer-encodes-with-the-exact-srgb-curve-and-blends-encoded.md) | rendering |
| 0051 | [uiv2 replays its last frame when nothing changed](0051-uiv2-replays-its-last-frame-when-nothing-changed.md) | rendering |
| 0052 | [uiv2 paints live parts over a replayed frame](0052-uiv2-paints-live-parts-over-a-replayed-frame.md) (superseded by 0286) | rendering |
| 0053 | [A modal owns its window's input; owners stack](0053-a-modal-owns-its-windows-input.md) | core |
| 0054 | [ember runs in the browser through WebAssembly and WebGPU](0054-ember-runs-in-the-browser-through-webassembly-and-webgpu.md) | rendering |
| 0055 | [A UI layer covers what it is drawn over, for the pointer](0055-a-ui-layer-covers-what-it-is-drawn-over.md) | core |
| 0056 | [uiv2 images filter in encoded sRGB, as CSS does](0056-uiv2-images-filter-in-encoded-srgb.md) | rendering |
| 0057 | [uiv2 elements take callbacks over the World events](0057-uiv2-elements-take-callbacks-over-the-world-events.md) (superseded by 0060) | api |
| 0058 | [Rounded clips through a per-batch rounded rect](0058-rounded-clips-through-a-per-batch-rounded-rect.md) (superseded by 0216) | rendering |
| 0059 | [ember/ui is uiv2: the old package removed, uiv2 renamed ui](0059-ember-ui-is-uiv2.md) | api |
| 0060 | [Back and key callbacks bubble from the focused element](0060-back-and-key-callbacks-bubble.md) | api |
| 0061 | [Picture cursors are Cursor values](0061-picture-cursors-are-cursor-values.md) | api |
| 0062 | [ui elements take a right click and drag-and-drop of their own](0062-ui-elements-take-a-right-click-and-drag-and-drop-of-their-own.md) | api |
| 0063 | [On the web, the page is the window's frame](0063-on-the-web-the-page-is-the-windows-frame.md) | platform |
| 0064 | [A server World is ember.New without presenting](0064-a-server-world-is-ember-new-without-presenting.md) (superseded by 0266) | net |
| 0065 | [2D entities replicate on the ground plane](0065-2d-entities-replicate-on-the-ground-plane.md) (superseded by 0266) | net |
| 0066 | [A Tiled map loads only the tilesets it uses](0066-a-tiled-map-loads-only-the-tilesets-it-uses.md) (superseded by 0067) | assets |
| 0067 | [A Tiled map reads only the tilesets it uses](0067-a-tiled-map-reads-only-the-tilesets-it-uses.md) | assets |
| 0068 | [A Tiled map hides nothing](0068-a-tiled-map-hides-nothing.md) | assets |
| 0069 | [Variants of a picture are made at load](0069-variants-of-a-picture-are-made-at-load.md) | rendering |
| 0070 | [Tiled classes are declared in Go](0070-tiled-classes-are-declared-in-go.md) | assets |
| 0071 | [Each system reads its own tile properties](0071-each-system-reads-its-own-tile-properties.md) | assets |
| 0072 | [A hidden capture draws only its frame](0072-a-hidden-capture-draws-only-its-frame.md) | rendering |
| 0073 | [A focused element under another's modal looks unfocused](0073-a-focused-element-under-anothers-modal-looks-unfocused.md) | core |
| 0074 | [A soft crowd never stacks on one point](0074-a-soft-crowd-never-stacks-on-one-point.md) (superseded by 0079, then 0264) | core |
| 0075 | [A wall seen from above is lit from every side](0075-a-wall-seen-from-above-is-lit-from-every-side.md) | rendering |
| 0076 | [A tile object casts as its tile](0076-a-tile-object-casts-as-its-tile.md) | rendering |
| 0077 | [What is lit around takes light past its corners](0077-what-is-lit-around-takes-light-past-its-corners.md) | rendering |
| 0078 | [A tile lit around is lit round its bodies too](0078-a-tile-lit-around-is-lit-round-its-bodies-too.md) | rendering |
| 0079 | [A soft crowd presses body against body](0079-a-soft-crowd-presses-body-against-body.md) (superseded by 0264) | core |
| 0080 | [Floats are laid out, text going round them](0080-floats-are-laid-out-text-going-round-them.md) | api |
| 0081 | [System fonts are an option of a Document](0081-system-fonts-are-an-option-of-a-document.md) | api |
| 0082 | [ui has the text elements pages are written with](0082-ui-has-the-text-elements-pages-are-written-with.md) | api |
| 0083 | [Overlay scrollbars are an option of a Document](0083-overlay-scrollbars-are-an-option-of-a-document.md) | api |
| 0084 | [A scrolling viewport is an option of a Document](0084-a-scrolling-viewport-is-an-option-of-a-document.md) | api |
| 0085 | [Browser sheets are an option of a Document](0085-browser-sheets-are-an-option-of-a-document.md) | api |
| 0086 | [Media queries are answered for the Document's viewport](0086-media-queries-are-answered-for-the-documents-viewport.md) | api |
| 0087 | [SVG is read by ember's own reader, imported where it is wanted](0087-svg-is-read-by-embers-own-reader-imported-where-it-is-wanted.md) | assets |
| 0088 | [Columns cut one flow, and a cut box stays one box](0088-columns-cut-one-flow-and-a-cut-box-stays-one-box.md) | api |
| 0089 | [A generated box is a node of its element](0089-a-generated-box-is-a-node-of-its-element.md) | api |
| 0090 | [A screen's text takes no selection until its sheet says so](0090-a-screens-text-takes-no-selection-until-its-sheet-says-so.md) | api |
| 0091 | [A window keeps the system's frame under its own title bar](0091-a-window-keeps-the-systems-frame-under-its-own-title-bar.md) | api |
| 0092 | [Presentational attributes are hints under every rule](0092-presentational-attributes-are-hints-under-every-rule.md) | api |
| 0093 | [A mask image is the shape of the background colour](0093-a-mask-image-is-the-shape-of-the-background-colour.md) (superseded by 0133) | rendering |
| 0094 | [Display table off a table is a block that shrinks and holds its floats](0094-display-table-off-a-table-is-a-block-that-shrinks-and-holds-its-floats.md) (superseded by 0105) | rendering |
| 0095 | [A Document answers what a tool asks about an element](0095-a-document-answers-what-a-tool-asks-about-an-element.md) | api |
| 0096 | [WebP pictures are read with the pictures of the web](0096-webp-pictures-are-read-with-the-pictures-of-the-web.md) | assets |
| 0097 | [A Document's sheets are changed through handles, once a frame](0097-a-documents-sheets-are-changed-through-handles-once-a-frame.md) | api |
| 0098 | [An svg element is one picture holding its markup](0098-an-svg-element-is-one-picture-holding-its-markup.md) | api |
| 0099 | [A page's fonts are fetched, and WOFF2 is read in pure Go](0099-a-pages-fonts-are-fetched-and-woff2-is-read-in-pure-go.md) | assets |
| 0100 | [The GPU holds a picture while the picture lives](0100-the-gpu-holds-a-picture-while-the-picture-lives.md) | rendering |
| 0101 | [Paint and hit testing skip the boxes out of view](0101-paint-and-hit-testing-skip-the-boxes-out-of-view.md) | rendering |
| 0102 | [A window's close is a request its rule answers](0102-a-windows-close-is-a-request-its-rule-answers.md) | api |
| 0103 | [An iframe shows a Document the program gives it](0103-an-iframe-shows-a-document-the-program-gives-it.md) | api |
| 0104 | [vertical-align places boxes on their line as Chrome does](0104-vertical-align-places-boxes-on-their-line-as-chrome-does.md) | api |
| 0105 | [A table is what display says, with the boxes it misses](0105-a-table-is-what-display-says-with-the-boxes-it-misses.md) | rendering |
| 0106 | [css asks what a unit stands for, and leaves layout the bounds over a percentage](0106-css-asks-what-a-unit-stands-for-and-leaves-layout-the-bounds-over-a-percentage.md) | rendering |
| 0107 | [ICO and BMP pictures are read by ember's own reader](0107-ico-and-bmp-pictures-are-read-by-embers-own-reader.md) | assets |
| 0108 | [A program follows the system's appearance and languages](0108-a-program-follows-the-systems-appearance-and-languages.md) | api |
| 0109 | [A right drag selects text only where a Document asks](0109-a-right-drag-selects-text-only-where-a-document-asks.md) | api |
| 0110 | [A Document scales what the wheel scrolls](0110-a-document-scales-what-the-wheel-scrolls.md) | api |
| 0111 | [A program scrolls a Document by an element](0111-a-program-scrolls-a-document-by-an-element.md) | api |
| 0112 | [Imported sheets are fetched, and spliced where the import stands](0112-imported-sheets-are-fetched-and-spliced-where-the-import-stands.md) | api |
| 0113 | [:has() flags its anchors before the cascade](0113-has-flags-its-anchors-before-the-cascade.md) (superseded by 0290 for an anchor's subtree) | api |
| 0114 | [Animations run on transitions' clock, over the cascade](0114-animations-run-on-transitions-clock-over-the-cascade.md) | rendering |
| 0115 | [An img chooses its picture as Chrome does](0115-an-img-chooses-its-picture-as-chrome-does.md) | api |
| 0117 | [A background keeps each longhand's list and paints its layers one by one](0117-a-background-keeps-each-longhands-list-and-paints-its-layers-one-by-one.md) | rendering |
| 0118 | [A filtered element is a picture drawn through WGSL effects](0118-a-filtered-element-is-a-picture-drawn-through-wgsl-effects.md) | rendering |
| 0119 | [A clip-path is a mask the GPU cuts by, and an outline the pointer is tested against](0119-a-clip-path-is-a-mask-the-gpu-cuts-by-and-an-outline-the-pointer-is-tested-against.md) | rendering |
| 0120 | [Container queries restyle after layout until their answers hold](0120-container-queries-restyle-after-layout-until-their-answers-hold.md) | api |
| 0121 | [A Document answers media features from the preferences it is given](0121-a-document-answers-media-features-from-the-preferences-it-is-given.md) | api |
| 0122 | [Each longhand declares how it animates, in the properties' table](0122-each-longhand-declares-how-it-animates-in-the-properties-table.md) | rendering |
| 0123 | [Math functions over percentages are a program layout runs](0123-math-functions-over-percentages-are-a-program-layout-runs.md) | api |
| 0124 | [A field's validity is a state ui keeps](0124-a-fields-validity-is-a-state-ui-keeps.md) | api |
| 0125 | [A subgrid's items size its grid's tracks, hoisted to its lines](0125-a-subgrids-items-size-its-grids-tracks-hoisted-to-its-lines.md) | rendering |
| 0126 | [An element is drawn in the scheme its color-scheme allows](0126-an-element-is-drawn-in-the-scheme-its-color-scheme-allows.md) | api |
| 0127 | [A first line is laid out in its own styles](0127-a-first-line-is-laid-out-in-its-own-styles.md) | api |
| 0128 | [Right to left is a mirror of the layout, and bidi orders each line](0128-right-to-left-is-a-mirror-of-the-layout-and-bidi-orders-each-line.md) | api |
| 0129 | [Spanners cut the flow in parts, each laid out alone](0129-spanners-cut-the-flow-in-parts-each-laid-out-alone.md) | api |
| 0130 | [A mixed element reads its group so far as a picture](0130-a-mixed-element-reads-its-group-so-far-as-a-picture.md) | rendering |
| 0131 | [Discrete values and composition move as Chrome's](0131-discrete-values-and-composition-move-as-chromes.md) | rendering |
| 0132 | [Border sides are mitered pieces smoothed by their own geometry](0132-border-sides-are-mitered-pieces-smoothed-by-their-own-geometry.md) | rendering |
| 0133 | [A masked element is a picture cut by the picture of its mask](0133-a-masked-element-is-a-picture-cut-by-the-picture-of-its-mask.md) | rendering |
| 0134 | [Counter styles are rules, the predefined ones a sheet of them](0134-counter-styles-are-rules-the-predefined-ones-a-sheet.md) | api |
| 0135 | [Small capitals and skipped ink are synthesised from the face's outlines](0135-small-capitals-and-skipped-ink-are-synthesised-from-the-faces-outlines.md) (superseded by 0182) | rendering |
| 0136 | [SVG pictures draw clips, masks, patterns, markers, images and text](0136-svg-pictures-draw-clips-masks-patterns-markers-images-and-text.md) | assets |
| 0137 | [A box placed past a scroller is moved back as it scrolls](0137-a-box-placed-past-a-scroller-is-moved-back-as-it-scrolls.md) | api |
| 0138 | [Animated pictures play as one texture per address](0138-animated-pictures-play-as-one-texture-per-address.md) | assets |
| 0139 | [Colours in any space are worked out in sRGB as the cascade reads them](0139-colours-in-any-space-are-worked-out-in-srgb-as-the-cascade-reads-them.md) | api |
| 0140 | [A Document's window focus is a state the cascade answers](0140-a-documents-window-focus-is-a-state-the-cascade-answers.md) | api |
| 0141 | [Keys and the arrows cross a frame; the frame fades and moves with its iframe](0141-keys-and-the-arrows-cross-a-frame-the-frame-fades-and-moves-with-its-iframe.md) | api |
| 0142 | [The pointer and the keys reach callbacks as a page's DOM events](0142-the-pointer-and-the-keys-reach-callbacks-as-a-pages-dom-events.md) | api |
| 0143 | [A face's look, and the faces a family has, follow its sheets](0143-a-faces-look-and-the-faces-a-family-has-follow-its-sheets.md) | rendering |
| 0144 | [A background clipped to text shows through a picture of its glyphs](0144-a-background-clipped-to-text-shows-through-a-picture-of-its-glyphs.md) | rendering |
| 0145 | [Text is shaped by a pure-Go OpenType layout reader](0145-text-is-shaped-by-a-pure-go-opentype-layout-reader.md) | rendering |
| 0146 | [A right-to-left scroller scrolls from zero to below it](0146-a-right-to-left-scroller-scrolls-from-zero-to-below-it.md) | api |
| 0147 | [Lines are clamped as Chrome clamps them](0147-lines-are-clamped-as-chrome-clamps-them.md) | api |
| 0148 | [Variable fonts are read in pure Go, and font-display is timed on the Document's clock](0148-variable-fonts-are-read-in-pure-go-and-font-display-is-timed-on-the-documents-clock.md) | rendering |
| 0149 | [Rounded sides are bands of the ring cut to their side, as Chrome paints them](0149-rounded-sides-are-bands-of-the-ring-cut-to-their-side-as-chrome-paints-them.md) | rendering |
| 0150 | [SVG filters run on the CPU over the pixels they show at](0150-svg-filters-run-on-the-cpu-over-the-pixels-they-show-at.md) (superseded by 0161) | assets |
| 0151 | [Stroked text is a font of its own, its glyphs' outlines stroked on the CPU](0151-stroked-text-is-a-font-of-its-own-glyphs-outlines.md) | rendering |
| 0152 | [The old attributes of tables, rules and fonts are hints as Chrome's](0152-the-old-attributes-of-tables-rules-and-fonts-are-hints-as-chromes.md) | api |
| 0153 | [Text is rasterized at its own size, and dashes are laid out in device pixels](0153-text-is-rasterized-at-its-own-size-and-dashes-are-laid-in-device-pixels.md) | rendering |
| 0154 | [Complex counter styles, inside markers and scroll state follow Chrome's algorithms](0154-complex-counter-styles-inside-markers-and-scroll-state-follow-chromes-algorithms.md) | rendering |
| 0155 | [The system says its contrast, forced colours and selection colours, read-only](0155-the-system-says-its-contrast-forced-colours-and-selection-colours-read-only.md) | api |
| 0156 | [Columns cut what they hold through one flow of units](0156-columns-cut-what-they-hold-through-one-flow-of-units.md) | rendering |
| 0157 | [Arabic is joined, and marks attached, by HarfBuzz's stages and masks](0157-arabic-is-joined-and-marks-attached-by-harfbuzzs-stages-and-masks.md) | rendering |
| 0158 | [Styled scrollbars are boxes of their parts, as Chrome's](0158-styled-scrollbars-are-boxes-of-their-parts-as-chromes.md) | api |
| 0159 | [A pattern is read as JavaScript, and a form is submitted by its button](0159-a-pattern-is-read-as-javascript-and-a-form-is-submitted-by-its-button.md) | api |
| 0160 | [A control of appearance: none is drawn from its CSS and its parts](0160-a-control-of-appearance-none-is-drawn-from-its-css-and-its-parts.md) | api |
| 0161 | [SVG filters run in the element's own space, with every primitive Chrome draws](0161-svg-filters-run-in-the-elements-own-space-with-every-primitive-chrome-draws.md) | assets |
| 0162 | [A copy puts the selection's markup beside its text](0162-a-copy-puts-the-selections-markup-beside-its-text.md) (superseded by 0224) | api |
| 0163 | [Scrolls snap and glide as Chrome's strategies, on the Document's clock](0163-scrolls-snap-and-glide-as-chromes-strategies-on-the-documents-clock.md) | api |
| 0164 | [Indic, Khmer, Myanmar and USE scripts are shaped by HarfBuzz's syllabic shapers](0164-indic-khmer-myanmar-and-use-scripts-are-shaped-by-harfbuzzs-syllabic-shapers.md) | rendering |
| 0165 | [A filter element runs on the GPU over an element's picture, and a drop cap is a trimmed float](0165-a-filter-element-runs-on-the-gpu-over-an-elements-picture-and-a-drop-cap-is-a-trimmed-float.md) | rendering |
| 0166 | [A page replays round its covered live parts, and a framed list shows over the window](0166-a-page-replays-round-its-covered-live-parts-and-a-framed-list-shows-over-the-window.md) (superseded by 0286) | rendering |
| 0167 | [Pictures load, play and choose again when a desktop Chrome does](0167-pictures-load-play-and-choose-again-when-a-desktop-chrome-does.md) | assets |
| 0168 | [Nested rules and @scope rules are read as flat rules of the sheet](0168-nested-rules-and-scope-rules-are-read-as-flat-rules-of-the-sheet.md) | api |
| 0169 | [The user's scrolls glide on Chrome's curves, and two-axis snaps land where both areas show](0169-the-users-scrolls-glide-on-chromes-curves-and-two-axis-snaps-land-where-both-areas-show.md) | api |
| 0170 | [What columns cut and a line clamp hides follow Chrome's ends](0170-what-columns-cut-and-a-line-clamp-hides-follow-chromes-ends.md) | rendering |
| 0171 | [Thai, Hangul and Hebrew are shaped as HarfBuzz, and a run between the text round it](0171-thai-hangul-and-hebrew-are-shaped-as-harfbuzz-and-a-run-between-the-text-round-it.md) | rendering |
| 0172 | [Colour fonts are drawn in pure Go, as pictures of their glyphs](0172-colour-fonts-are-drawn-in-pure-go-as-pictures-of-their-glyphs.md) | rendering |
| 0173 | [Anchors are read from the last layout and laid out again until they settle](0173-anchors-are-read-from-the-last-layout-and-laid-out-again-until-they-settle.md) | rendering |
| 0174 | [Registered custom properties and the functions a cascade substitutes](0174-registered-custom-properties-and-the-functions-a-cascade-substitutes.md) | api |
| 0175 | [Relative snaps keep their unsnapped axes, and a held track pages on](0175-relative-snaps-keep-their-unsnapped-axes-and-a-held-track-pages-on.md) | api |
| 0176 | [Vertical writing modes are laid out turned into their own frame](0176-vertical-writing-modes-are-laid-out-turned-into-their-own-frame.md) | rendering |
| 0177 | [Lines are chosen again after the greedy ones, and calc-size() is a keyword scaled](0177-lines-are-chosen-again-after-the-greedy-ones-and-calc-size-is-a-keyword-scaled.md) (partly superseded by 0269) | api |
| 0178 | [Spaces break-spaces keeps are units of a line, and break-all reads letters as ideographs](0178-spaces-break-spaces-keeps-are-units-of-a-line-and-break-all-reads-letters-as-ideographs.md) | api |
| 0179 | [A collapsed column narrows a stretched table, but a flex row's](0179-a-collapsed-column-narrows-a-stretched-table-but-a-flex-rows.md) | api |
| 0180 | [Characters stand by UAX #50, in their faces' vertical metrics](0180-characters-stand-by-uax-50-in-their-faces-vertical-metrics.md) | rendering |
| 0181 | [scrollbar-color's bars lie over the content, and both-edges keeps two gutters](0181-scrollbar-color-bars-lie-over-the-content-and-both-edges-keep-two-gutters.md) | api |
| 0182 | [Skipped ink follows the glyphs drawn and Chrome's table of characters](0182-skipped-ink-follows-the-glyphs-drawn-and-chromes-table-of-characters.md) | rendering |
| 0183 | [Text is shaped as one across elements of one font and spacing](0183-text-is-shaped-as-one-across-elements-of-one-font-and-spacing.md) | api |
| 0184 | [A control's generated content is laid out round a box of its parts](0184-a-controls-generated-content-is-laid-out-round-a-box-of-its-parts.md) | api |
| 0185 | [Boxes side by side are lanes, and a framed block round a spanner is laid out per part](0185-boxes-side-by-side-are-lanes-and-a-framed-wrapper-is-laid-out-per-part.md) | rendering |
| 0186 | [A variable font's layout is shaped at its instance](0186-a-variable-fonts-layout-is-shaped-at-its-instance.md) | rendering |
| 0187 | [Han punctuation is trimmed by halt, and autospace is room after a character](0187-han-punctuation-is-trimmed-by-halt-and-autospace-is-room-after-a-character.md) | rendering |
| 0188 | [A styled first line measures its whole block](0188-a-styled-first-line-measures-its-whole-block.md) | api |
| 0189 | [An underline is placed by its decorating box, as Chrome places it](0189-an-underline-is-placed-by-its-decorating-box-as-chrome-places-it.md) | rendering |
| 0190 | [Line ends are shaped again and carets share a ligature](0190-line-ends-are-shaped-again-and-carets-share-a-ligature.md) | api |
| 0191 | [Markers are numbered apart from the list-item counter](0191-markers-are-numbered-apart-from-the-list-item-counter.md) | rendering |
| 0192 | [text-box-trim follows Chrome's lines into columns and floats](0192-text-box-trim-follows-chromes-lines-into-columns-and-floats.md) | rendering |
| 0193 | [Vertical lines are selected in the flow of their lines](0193-vertical-lines-are-selected-in-the-flow-of-their-lines.md) | api |
| 0194 | [A float after text is placed as its lines are broken](0194-a-float-after-text-is-placed-as-its-lines-are-broken.md) | rendering |
| 0195 | [line-break strictness reclasses characters before UAX #14](0195-line-break-strictness-reclasses-characters-before-uax-14.md) | rendering |
| 0196 | [Two ASCII characters break by Chrome's table, measured in Chrome](0196-two-ascii-characters-break-by-chromes-table-measured-in-chrome.md) | rendering |
| 0197 | [Text right to left and sideways is shaped as one, and a reshaped end keeps its joins](0197-text-right-to-left-and-sideways-is-shaped-as-one-and-a-reshaped-end-keeps-its-joins.md) | api |
| 0198 | [Scrollbar parts take the pointer's states, and gutters scroll as Chrome's](0198-scrollbar-parts-take-the-pointers-states-and-gutters-scroll-as-chromes.md) | api |
| 0199 | [A control's parts are hovered and pressed as Chrome's shadow elements](0199-a-controls-parts-are-hovered-and-pressed-as-chromes-shadow-elements.md) | api |
| 0200 | [Positioned boxes are lanes beside the flow, and forced breaks in lanes start Chrome's runs](0200-positioned-boxes-and-forced-breaks-in-lanes-follow-chromes-runs.md) | rendering |
| 0201 | [An optgroup is a label row of a select's list](0201-an-optgroup-is-a-label-row-of-a-selects-list.md) | api |
| 0202 | [A select with multiple or a size is a listbox of rows in the page](0202-a-select-with-multiple-or-a-size-is-a-listbox-of-rows-in-the-page.md) | api |
| 0204 | [A positioned box is laid out in its containing block's frame](0204-a-positioned-box-is-laid-out-in-its-containing-blocks-frame.md) | rendering |
| 0206 | [A select's type-ahead and a listbox's autoscroll follow Chrome's](0206-a-selects-type-ahead-and-a-listboxs-autoscroll-follow-chromes.md) | api |
| 0207 | [A resizer writes the box's size into its style, and parts restyle as Chrome's bars](0207-a-resizer-writes-the-boxs-size-into-its-style-and-parts-restyle-as-chromes-bars.md) | api |
| 0208 | [Custom properties in a cycle compute as invalid, as Chrome's cascade finds them](0208-custom-properties-in-a-cycle-compute-as-invalid-as-chromes-cascade-finds-them.md) | api |
| 0209 | [Last baselines and safe alignment share groups as Chrome's](0209-last-baselines-and-safe-alignment-share-groups-as-chromes.md) | api |
| 0210 | [Marks of vertical lines are measured in their flow, and a fallback stands by its own metrics](0210-marks-of-vertical-lines-are-measured-in-their-flow-and-a-fallback-stands-by-its-own-metrics.md) | rendering |
| 0211 | [A face's chws spaces its pairs, and vertical text trims by vhal](0211-a-faces-chws-spaces-its-pairs-and-vertical-text-trims-by-vhal.md) | rendering |
| 0212 | [A picture takes its natural size in its own writing mode](0212-a-picture-takes-its-natural-size-in-its-own-writing-mode.md) | rendering |
| 0213 | [A page's textarea resizes, and sideways lines are spaced as horizontal ones](0213-a-pages-textarea-resizes-and-sideways-lines-are-spaced-as-horizontal-ones.md) | api |
| 0214 | [translate, rotate and scale are their own values before transform](0214-translate-rotate-and-scale-are-their-own-values-before-transform.md) (partly superseded by 0267) | rendering |
| 0215 | [A subgrid's axes are its grid's by their frames](0215-a-subgrids-axes-are-its-grids-by-their-frames.md) | rendering |
| 0216 | [A clip under a rotation or a skew cuts in its own space](0216-a-clip-under-a-rotation-or-a-skew-cuts-in-its-own-space.md) | rendering |
| 0217 | [Line metrics round to device pixels as Chrome's](0217-line-metrics-round-to-device-pixels-as-chromes.md) | api |
| 0218 | [A br clears from the end of its line, and blocks follow the floats where they were laid out](0218-a-br-clears-from-the-end-of-its-line-and-blocks-follow-the-floats-where-they-were-laid-out.md) | rendering |
| 0219 | [A transform holds fixed boxes, and a point hits through it as its pixel square](0219-a-transform-holds-fixed-boxes-and-a-point-hits-through-it-as-its-pixel-square.md) | rendering |
| 0220 | [A turned picture's and border's edges are covered by their distance](0220-a-turned-pictures-and-borders-edges-are-covered-by-their-distance.md) | rendering |
| 0221 | [A vertical root scrolls its viewport along its blocks](0221-a-vertical-root-scrolls-its-viewport-along-its-blocks.md) (superseded by 0226 for the keys) | api |
| 0222 | [A press inside the selection drags its text, and a long press selects a word](0222-a-press-inside-the-selection-drags-its-text-and-a-long-press-selects-a-word.md) | api |
| 0223 | [A vertical drop cap is the horizontal one turned, and an element is never one](0223-a-vertical-drop-cap-is-the-horizontal-one-turned-and-an-element-is-never-one.md) | rendering |
| 0224 | [A rich copy writes Chrome's markup](0224-a-rich-copy-writes-chromes-markup.md) | api |
| 0225 | [Letter-spacing leaves cursive scripts unspaced, and old Arabic faces join](0225-letter-spacing-leaves-cursive-scripts-unspaced-and-old-arabic-faces-join.md) | rendering |
| 0226 | [The page keys scroll as they point, and Space along the blocks](0226-the-page-keys-scroll-as-they-point-and-space-along-the-blocks.md) | api |
| 0227 | [What no face has falls back to the machine's faces, as Chrome asks the platform](0227-what-no-face-has-falls-back-to-the-machines-faces-as-chrome-asks-the-platform.md) | rendering |
| 0228 | [Flex lines balance by least squares, as Chrome sizes them](0228-flex-lines-balance-by-least-squares-as-chrome-sizes-them.md) | rendering |
| 0229 | [WPT reftests run on ember against ember, and against Chrome](0229-wpt-reftests-run-on-ember-against-ember-and-against-chrome.md) | tools |
| 0230 | [A sheet is decoded as CSS Syntax decodes bytes](0230-a-sheet-is-decoded-as-css-syntax-decodes-bytes.md) | api |
| 0234 | [WPT reftests draw glyphs at their exact coverage](0234-wpt-reftests-draw-glyphs-at-their-exact-coverage.md) | tools |
| 0242 | [Line and paragraph separators break their line, where Chrome does not](0242-line-and-paragraph-separators-break-their-line-where-chrome-does-not.md) | rendering |
| 0246 | [clip cuts a positioned box to its rect, as an overflow clip its fixed boxes keep](0246-clip-cuts-a-positioned-box-to-its-rect-as-an-overflow-clip-its-fixed-boxes-keep.md) | rendering |
| 0259 | [A browser's default monospace is 13px where no absolute size stands above it](0259-a-browsers-default-monospace-is-13px-where-no-absolute-size-stands-above-it.md) (superseded by 0263) | rendering |
| 0263 | [The reftests' Chrome sizes its default monospace, and draws it in Go Mono](0263-the-reftests-chrome-sizes-its-default-monospace-and-draws-it-in-go-mono.md) | tools |
| 0264 | [The soft crowd is removed](0264-the-soft-crowd-is-removed.md) | core |
| 0265 | [Automation stays in the game's process](0265-automation-stays-in-the-games-process.md) | tools |
| 0266 | [ember has no networking](0266-ember-has-no-networking.md) | core |
| 0267 | [3D transform values are kept and drawn flattened](0267-3d-transform-values-are-kept-and-drawn-flattened.md) | rendering |
| 0268 | [calc-size() widths are worked after their basis](0268-calc-size-widths-are-worked-after-their-basis.md) (superseded by 0269) | api |
| 0269 | [calc-size() is worked in every place a size is chosen](0269-calc-size-is-worked-in-every-place-a-size-is-chosen.md) | api |
| 0270 | [A file dialog answers in a later frame](0270-a-file-dialog-answers-in-a-later-frame.md) | core |
| 0271 | [A notification is a notifier's, and macOS shows it from a bundle](0271-a-notification-is-a-notifiers-and-macos-shows-it-from-a-bundle.md) | api |
| 0272 | [A tile or a sheet frame is sampled inside itself](0272-a-tile-or-a-sheet-frame-is-sampled-inside-itself.md) | rendering |
| 0273 | [A program's menus are one model each platform shows](0273-a-programs-menus-are-one-model-each-platform-shows.md) | api |
| 0274 | [A program keeps the display awake while it holds a request](0274-a-program-keeps-the-display-awake-while-it-holds-a-request.md) | api |
| 0275 | [The tray and the Dock show the menu model](0275-the-tray-and-the-dock-show-the-menu-model.md) | api |
| 0276 | [A locked pointer is the window's and reads by deltas](0276-a-locked-pointer-is-the-windows-and-reads-by-deltas.md) | api |
| 0277 | [A page Document hears its keys before ui acts](0277-a-page-document-hears-its-keys-before-ui-acts.md) | api |
| 0278 | [An element of a tag ui has none for carries its name](0278-an-element-of-a-tag-ui-has-none-for-carries-its-name.md) | api |
| 0279 | [Chrome 159's computed values are followed where they follow the spec](0279-chrome-159s-computed-values-are-followed-where-they-follow-the-spec.md) | api |
| 0280 | [A picture is decoded at the size it is shown at](0280-a-picture-is-decoded-at-the-size-it-is-shown-at.md) | rendering |
| 0281 | [A Document names the faces of the generic families](0281-a-document-names-the-faces-of-the-generic-families.md) | api |
| 0282 | [A ruby is a line of columns, each an annotation on its base](0282-a-ruby-is-a-line-of-columns-each-an-annotation-on-its-base.md) | rendering |
| 0283 | [A page replays round an element whose painted values move](0283-a-page-replays-round-an-element-whose-painted-values-move.md) (superseded by 0286) | rendering |
| 0284 | [A page drawing pictures replays its passes](0284-a-page-drawing-pictures-replays-its-passes.md) | rendering |
| 0285 | [A computed style is shared groups, and only what rules set is applied](0285-a-computed-style-is-shared-groups-and-only-what-rules-set-is-applied.md) | api |
| 0286 | [Paint keeps what it drew in chunks the GPU holds](0286-paint-keeps-what-it-drew-in-chunks-the-gpu-holds.md) | rendering |
| 0287 | [A window on demand sleeps until something asks for a frame](0287-a-window-on-demand-sleeps-until-something-asks-for-a-frame.md) | core |
| 0288 | [A stylesheet is parsed once, where its text arrives](0288-a-stylesheet-is-parsed-once-where-its-text-arrives.md) | api |
| 0289 | [Layout runs only where something changed](0289-layout-runs-only-where-something-changed.md) | rendering |
| 0290 | [A :has() above the subject restyles its subjects](0290-a-has-above-the-subject-restyles-its-subjects.md) | api |
| 0291 | [Classic bars are drawn as Chrome's](0291-classic-bars-are-drawn-as-chromes.md) | api |
| 0292 | [A window pops up the system's own menu between frames](0292-a-window-pops-up-the-systems-own-menu-between-frames.md) | api |
| 0293 | [A frame's parts are timed by ember's own clock](0293-a-frames-parts-are-timed-by-embers-own-clock.md) | core |
| 0294 | [The system's items on text come from a text view](0294-the-systems-items-on-text-come-from-a-text-view.md) | api |
| 0295 | [Every cache is listed, measured and emptied through one registry](0295-every-cache-is-listed-measured-and-emptied.md) | api |
| 0296 | [A long line draws what shows, and a frame what fits](0296-a-long-line-draws-what-shows-and-a-frame-what-fits.md) | rendering |
| 0297 | [Glyph positions are quantized in the window's grid](0297-glyph-positions-are-quantized-in-the-windows-grid.md) | rendering |
| 0298 | [A gradient is one quad reading a ramp of its colours](0298-a-gradient-is-one-quad-reading-a-ramp-of-its-colours.md) | rendering |
| 0299 | [The stylesheet language becomes optional](0299-the-stylesheet-language-becomes-optional.md) | api |
| 0300 | [An element is given its behaviour, a tag only asks for one](0300-an-element-is-given-its-behaviour-a-tag-only-asks-for-one.md) | api |
| 0301 | [The engine and the stylesheet language meet at one contract](0301-the-engine-and-the-stylesheet-language-meet-at-one-contract.md) | core |
| 0302 | [css reaches a Document through a door no program can open](0302-css-reaches-a-document-through-a-door-no-program-can-open.md) | core |
| 0303 | [An element is styled from Go, beside its style attribute](0303-an-element-is-styled-from-go-beside-its-style-attribute.md) | api |
| 0304 | [A variable and a sum are written in Go](0304-a-variable-and-a-sum-are-written-in-go.md) | api |
| 0305 | [A program gives its Documents their default look](0305-a-program-gives-its-documents-their-default-look.md) | api |
| 0306 | [A measure between two frames takes in nothing that arrived](0306-a-measure-between-two-frames-takes-in-nothing-that-arrived.md) | api |
| 0307 | [A program's own look and fonts are given in Go](0307-a-programs-own-look-and-fonts-are-given-in-go.md) | api |
| 0308 | [A font fetcher hands over what it holds, or its fetch](0308-a-font-fetcher-hands-over-what-it-holds-or-its-fetch.md) | api |
| 0309 | [A script's value past its property's range is kept where Chrome keeps it](0309-a-scripts-value-past-its-propertys-range-is-kept-where-chrome-keeps-it.md) | api |
| 0310 | [An element is drawn as the gauge it is where its appearance is auto](0310-an-element-is-drawn-as-the-gauge-it-is-where-its-appearance-is-auto.md) | api |
| 0311 | [Text being composed is the input's until it ends](0311-text-being-composed-is-the-inputs-until-it-ends.md) | api |
| 0312 | [A pointer out of the window is over nothing](0312-a-pointer-out-of-the-window-is-over-nothing.md) | api |
| 0313 | [On a phone a program is one view, and the first finger its pointer](0313-on-a-phone-a-program-is-one-view-and-the-first-finger-its-pointer.md) | core |
| 0314 | [A picture drawn again unchanged keeps its texture](0314-a-picture-drawn-again-unchanged-keeps-its-texture.md) | rendering |
| 0315 | [A batch of plain colours runs a solid shader](0315-a-batch-of-plain-colours-runs-a-solid-shader.md) | rendering |
| 0316 | [Selectors are filed by what their subject asks](0316-selectors-are-filed-by-what-their-subject-asks.md) | core |
| 0317 | [A drop cap's box reaches its ink](0317-a-drop-caps-box-reaches-its-ink.md) | rendering |
| 0318 | [Selector buckets are keyed by name hashes](0318-selector-buckets-are-keyed-by-name-hashes.md) | core |
| 0319 | [A :has() restyles when its answer turns](0319-a-has-restyles-when-its-answer-turns.md) | core |
| 0320 | [A name read above restyles where the others are](0320-a-name-read-above-asks-for-the-others.md) | core |
| 0321 | [A control carries its style, and the program wins over it](0321-a-control-carries-its-style-and-the-program-wins-over-it.md) | api |
| 0322 | [One tree, in package dom, for apps and for web pages](0322-one-tree-in-package-dom.md) | api |
| 0323 | [A fetcher of pictures or fonts is handed the request modifiers](0323-a-fetcher-of-pictures-or-fonts-is-handed-the-request-modifiers.md) | api |
| 0324 | [A control the page frames drops its own frame](0324-a-control-the-page-frames-drops-its-own-frame.md) | api |
| 0325 | [Lines break between words by Chrome's lists, imported where wanted](0325-lines-break-between-words-by-chromes-lists-imported-where-wanted.md) | rendering |
| 0326 | [The pointer hits by a whole CSS pixel everywhere](0326-the-pointer-hits-by-a-whole-css-pixel-everywhere.md) | rendering |
| 0327 | [Linux's font library says which font draws what a page lacks](0327-linuxs-font-library-says-which-font-draws-what-a-page-lacks.md) | rendering |
| 0328 | [In a browser's page on a Mac, the machine's faces come before ember's](0328-in-a-browsers-page-on-a-mac-the-machines-faces-come-before-embers.md) | rendering |
| 0329 | [The system colours on Windows are Windows' own](0329-the-system-colours-on-windows-are-windows-own.md) | ui |

## Writing one

- Only engine decisions belong here: a real choice between alternatives that would be costly to reverse. Implementation details belong in package docs, and design notes in [design](../design).
- Record a decision once it has settled, not at every step of a change.
- Copy [TEMPLATE.md](TEMPLATE.md) to `NNNN-short-title.md` with the next number, and add a row above, in the same commit as the change.
- Keep it under a screen. If there was no alternative, it isn't a decision.
- Never rewrite an accepted decision: write a new one and mark the old one `Superseded by [NNNN](…)`.
