# 0265. Automation stays in the game's process

- Status: Accepted
- Date: 2026-11-30
- Area: tools
- Owner: engine

## Context

[0013](0013-every-rpc-uses-connect.md) served automation and a scene service over Connect, from `.proto` files in `proto/`, so that Studio, browsers and grpcurl could drive a running game from outside. Nothing came to use it: the engine's tests, the tileset tool and a game's debug panel all drive their game in its own process. Merlin, 2026-11-30, of the proto: "remove it, old idea".

## Decision

- `proto/`, the code generated from it, the server that spoke it (`EMBER_AUTOMATION`, `EMBER_AUTOMATION_TOKEN`), the scene service, and the property paths and entity listings only the server read are removed, with Connect and protobuf from `go.mod`.
- Automation is what a game's own process uses: `automation.New`, `Recording`, the registry its widgets record into, acts, and the game's actions.

## Alternatives

- Keep the server off by default: code and dependencies nobody runs, and a second way to reach a game that the docs must keep describing.

## Consequences

Tests and tools drive a game as before, in its process. A tool that needs to reach a running game from outside is built when one is wanted, on what it then needs.
