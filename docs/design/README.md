# Design notes

Proposals and design records behind the engine. A proposal waits here for the user's review before anything is built; once a choice settles, it is recorded in [Decisions](../99-decisions/README.md). These notes are not the guide: the guide documents only what exists.

| Note | Status |
|---|---|
| [The rewrite tool: the mechanical changes of ember without CSS](rewrite-tool.md) | Built, one kind of rule at a time (ember#870) |
| [What holds ui/css together: its files, their homes, the cycles between them](ui-css-map.md) | Measured (ember#888) |
| [Windows, dialogs and their components](ui-windows.md) | Built in ui/kit and the tileset tool |
| [Tiled maps: the whole map, and nothing ignored silently](tiled-maps.md) | Approved (decision 0068); step A built |
| [Tints, recolours and masks: variants of a picture without a new picture](masks-and-recolours.md) | Built (decision 0069) |
| [Tiled tile properties](tiled-tile-properties.md) | Built (decision 0043) |
| [2D lights and shadows](2d-lighting.md) | Built (decision 0042) |
| [One renderer on WebGPU](webgpu.md) | Built (decision 0041); OpenGL removed |
| [UI components for tool panels, and an inspector example](history/ui-inspector.md) | Built in ember/ui, removed with it (decision 0059) |
| [Performance: 600 fps at the start, 200,000 entities above 60 fps](performance.md) | Done (2026-10-31) |
| [Kept paint: chunks the GPU holds](kept-paint.md) | Approved (decision 0286); being built, ember#753: PR 10 on main |
| [Collapsible and closable panels, and the demo's debug controls](panels.md) | Built in the old ember/ui, removed with it (decision 0059) |
| [2D rendering: batching and what each frame costs](2d-batching.md) | Items 0–2 built; the rest left with OpenGL |
| [Input: keyboard and mouse](input.md) | Review of the input API |
| [UI as entities (ember/ui, before 0059)](history/ui-v1.md) | Superseded by decision 0059 |
| [Scenes and nodes](scenes.md) | Approved; phases 1 to 3 landed |
| [Explicit services](explicit-services.md) | Built (decision 0015) |
| [Audio](audio.md) | Built (decision 0020) |
| [2D as entities](2d.md) | Built |
| [2D on screen](2d-screen.md) | Built |
| [Tilemaps and 2D collision](tilemaps-and-collision.md) | Built |
| [Particles, easing and curves](particles-and-easing.md) | Built |
| [The 3D API](3d.md) | On hold |
| [uiv2: HTML elements and a CSS subset, from Go](ui.md) | Built: `ember/ui` (decisions 0049, 0059) |
| [The tiled picture](tiled-picture.md) | Steps 1 and 2 built (the picture, `light.AmbientMap`) |
| [Web: ember in the browser](web.md) | Built (decision 0054): W0–W3 |
| [Online spike](online-spike.md) | Dropped: ember has no networking (decision 0266) |
| [Guide plan](guide-plan.md) | How the guide is written |
