# 0266. ember has no networking

- Status: Accepted
- Date: 2026-11-30
- Area: core
- Owner: engine

## Context

ember began as an engine for online games: an authoritative server ([0001](0001-the-server-is-authoritative.md)) with client prediction ([0002](0002-fixed-step-simulation-with-prediction.md)), pluggable transports and QUIC ([0005](0005-transports-are-pluggable.md)), a cgo-free server World ([0004](0004-servers-stay-pure-go.md), [0064](0064-a-server-world-is-ember-new-without-presenting.md)) and 2D poses on the wire ([0065](0065-2d-entities-replicate-on-the-ground-plane.md)). No game or example used it, and the guide never described it. Merlin, 2026-11-30: "remove also from ember network, not used and undocumented"; ember is a Go game engine, nothing more.

## Decision

- The `net` package, its QUIC transport and test helpers, the replication of `node/node3d` (`Replicator`, `SceneSpawner`, `RegisterScenes`), `internal/netside` and the `server` package are removed, with quic-go from `go.mod`.
- Gameplay still runs in `FixedUpdate` at a fixed step, and rendering interpolates between steps, as 0002 set.
- The pure packages still never import cgo, the GPU or a platform, so they build with `CGO_ENABLED=0`, for the browser among others; `ember/go.mod` still never depends on a game module. `TestThePurePackagesStayPureGo` guards it.

## Alternatives

- Keep `net` unused until a game goes online: about 5,000 lines nobody runs, drifting from the engine round them.

## Consequences

A game that goes online brings its own networking, or the engine grows it again from that game's needs. A headless World is `ember.New(ember.Headless())`.
