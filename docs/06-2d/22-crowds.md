# Crowds

A crowd is many bodies chasing the same thing: a horde on the hero, a herd at a gate. Made of plain bodies, it jams: each body stops at the next, and the ones behind wait in a queue. Made of soft bodies, it doesn't: a soft body slides past the others as it walks, so the crowd presses round what it chases, body against body, and goes round walls and pillars.

Soft bodies are ordinary `collide` bodies with one option more, moved by the same `space.Move` and kept by the same tracker.

Here 300 of them chase a red box round a room with four pillars. Each walks straight at the box; nothing else steers them.

![300 green boxes following a red one round a stone room, pressing round it and sliding along the pillars, a few held behind a pillar](crowds.gif "ember · crowds")

## When to use it

- Many bodies of one kind that must not stack on one point, and must not jam either: monsters, sheep, a crowd leaving a stadium.
- They move through a collision space, among solid tiles and bodies that aren't soft, such as the hero.

When not:

- A few bodies that must stop at each other exactly, as a hero stops at a door: plain bodies do that.
- Bodies that must push each other, with mass and speed, such as crates and balls: a crowd is not physics.
- Bodies that must find their way round a maze: a crowd only keeps its bodies apart, and where they go is the game's to say, through [pathfinding](09-collision.md#pathfinding).

## The room

The room is a tile map of solid walls, as in [Collision](09-collision.md), with four pillars.

[room.go](../../examples/44-crowds/room.go)

## The crowd

`collide.Soft(push)` makes a body soft. The crowd's bodies are 16 × 10 boxes, each drawn as a box of that size, so what you see is what collides.

The box they chase is a plain body. It is put where it goes each fixed step, round a loop or under the pointer, not moved through the space: put there, nothing stops it.

The chase walks every body straight at the box, 60 points a second, through `space.Move`. P steps every body's push through 1, 0.5 and 0.1 with `SetSoft`.

[crowd.go](../../examples/44-crowds/crowd.go)

The tracker does the rest, once a fixed step.

[main.go](../../examples/44-crowds/main.go)

## The interface

| Name | Takes | Gives | What it does |
|---|---|---|---|
| `collide.Soft(push)` | `push float32`, 0 to 1 | a `BodyOption` | Makes the body soft, given to `collide.NewBody` with its shape and other options. |
| `body.Soft()` | nothing | `float32` | The body's push: 0 for a body that isn't soft. |
| `body.SetSoft(push)` | `push float32` | nothing | Sets the push at run time; 0 makes the body plain again. |

- `push` is how fast overlapping soft bodies are pushed apart, as the share of their overlap closed each fixed step, and how fast a packed spot spreads. Values outside 0 to 1 are clamped to it.
- Each body pushes at its own rate: of two bodies apart at 1 and 0.1, the first moves ten times as far.
- A trigger is never soft. `Soft(1)` on one is ignored, though its `Soft()` still reads 1.
- A body made soft, or plain again, changes over at its next move or at the tracker's next fixed step, whichever comes first, and is kept apart from the others from the tracker's next fixed step.
- Soft bodies cast no shadow: `light.OccludersFrom(space)` leaves them out.

## What a soft body's move does

`space.Move(owner, delta)` works as for any body, with one difference among soft bodies:

- A soft body never stops at another soft body, and `Move` reports no hit between two of them.
- It never walks into the soft bodies near it either. Of its move, it drops only the part that would take it into one, and keeps the rest, so it slides along the crowd and round it.
- It still stops exactly at solids and at bodies that aren't soft, and slides along them, as any body does.

## What the tracker does each fixed step

`collide.NewTracker(space)`, late in each fixed step, after the moves:

1. Files every soft body where it now stands.
2. Finds the pairs of soft bodies that overlap, each body read as the ellipse its box holds, and pushes the two apart, each half the way, times its own push.
3. Where soft bodies are packed tighter than touching bodies can be, spreads them out of that spot into ones with room.
4. Notes, for each body, the soft bodies near it, which its moves until the next step keep clear of.

Every push slides along solids and bodies that aren't soft, and is at most a quarter of the body's smaller side a step, so a pile opens over a few steps rather than bursting.

## What it guarantees

- Soft bodies stop at solids and at bodies that aren't soft, and never push either.
- No two soft bodies stand on one point, and a settled crowd barely overlaps: of 150 pressed round a box in the engine's own test, no touching pair overlaps by more than a third of a body.
- A crowd stands in no rows or files, and bodies arriving behind others go round them.
- It is deterministic: the same moves, in the same order, give the same positions.

## What it does not do

- **Find a way.** A body walks where its moves say. Here a few walk straight at the box from behind a pillar and stay there; a game steers its crowd with a [flow field](09-collision.md#a-horde).
- **Make way.** A plain body moving into the crowd stops at its soft bodies, as at any body: a crowd can hem the hero in. Only putting a plain body somewhere, as the box is put, takes it through.
- **Mind groups among themselves.** `Group` and `CollidesWith` decide what a soft body stops at, but every soft body keeps apart from every other, whatever their groups.
- **Report contacts.** No hit, event or list says which soft bodies touch.
- **Take settings.** How tight a crowd may pack, how many neighbours each body keeps clear of and how far it looks for them are fixed in the engine.

## What it costs

Per fixed step, on the CPU, the tracker and every body's move together, measured on an Apple M-series Mac (`go test -run xxx -bench Soft ./collide`, medians of three runs):

| Soft bodies | Where they are | ms a step |
|---|---|---|
| 300 | spread over a level 2,600 points across | 0.09 |
| 300 | piled on their goal | 0.10 |
| 2,000 | piled on their goal | 0.90 |
| 20,000 | spread over a disc 3,400 points across | 5.7 |
| 20,000 | piled on their goal | 10.4 |

It grows with how many bodies there are and how tightly they press: a pile costs most, since every body touches several others.

[Decision 0079](../99-decisions/0079-a-soft-crowd-presses-body-against-body.md) records why the crowd works this way, and the two it supersedes what it did before.

## Try it

[44-crowds](../../examples/44-crowds)
