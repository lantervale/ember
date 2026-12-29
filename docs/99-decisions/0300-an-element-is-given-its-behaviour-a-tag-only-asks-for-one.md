# 0300. An element is given its behaviour, a tag only asks for one

- Status: Accepted
- Date: 2026-12-22
- Area: api
- Owner: architect

## Context

What a control does hangs on its tag: `ui`, `ui/layout` and `ui/paint` test for a button, an input or a dialog by name. The kit leaves HTML (decision 0299), so an element with no known tag must be able to press, edit text or open as a modal.

## Decision

- An element has at most one behaviour, given as it is built by an argument beside its others: `ui.Element("save", ui.Press(), ui.OnClick(save))`. The last one given holds. `ui.BehaviourOf(n)` reads it back.
- A tag asks the same way. One table in `ui/internal/dom` says which behaviour each tag has (`button` presses), an `input`'s by its type, and an element given one of its own no longer has its tag's. Nothing else maps a tag to what it does.
- The engine asks `dom.BehaviourOf(n)` wherever it tests a tag to know what an element does: its control, focus, keys, clicks, forms, labels, automation, the parts paint draws for it, the size layout gives them. The control behind it (`ui/control`) is the same whatever the tag.
- What a tag looks like stays the tag's: its default rules, a button's label in the middle of its height, the margins a resize writes, what a copy writes. A neutral element is given none of it, and says it by its style (`align-content: center`).
- A behaviour's settings stay the attributes it reads today (`disabled`, `value`, `open`…) with the arguments that set them. Only a default that HTML gives a tag stays with the tag: a `button` with no `type` submits its form, an element given `ui.Press()` does when its `type` is `submit`.
- **A closed modal is hidden by the engine**, whatever its style says, as what a closed disclosure holds is (28 December 2026, #937): a program never means to show one, and forgetting the rule left a question lying on the page. A `dialog` of HTML stays its sheet's to hide, as a page may show it closed.
- **An `img` given another behaviour shows no picture**: it has one behaviour, the last one given, like any element (28 December 2026, #937).
- Each behaviour is one pull request, in new files, with a test on a neutral element that does everything the tag's own tests do.

| Behaviour | Argument | Tags that ask for it |
| --- | --- | --- |
| press | `ui.Press()` | `button`; `input` of type `button`, `submit`, `reset` |
| text editing | `ui.EditLine()`, `ui.EditText()` | `input` of a text type, `number` one of them; `textarea` |
| choice | `ui.Choose()`, and `ui.Option()` on each thing it offers | `select`, `option` |
| modal | `ui.Modal()` | `dialog` |
| disclosure | `ui.Disclose()`, and `ui.Discloser()` on the part that opens it | `details`, `summary` |
| picture | `ui.ShowPicture()` | `img` |
| progress | `ui.ShowProgress()` | `progress` |
| label | `ui.Labels()` | `label` |
| check | `ui.Check()` | `input` of type `checkbox`, a switch included |
| range | `ui.Range()` | `input` of type `range` |

Ten behaviours: the eight of the plan, and check and range, which the kit's checkbox, switch and slider need, with number entry a kind of text editing (Merlin, 22 December 2026). The other input types (`radio`, `file`, `color`…) stay their tag's until the later plan on the other tags.

Press sets the pattern. The other names are a first pass, settled by each one's pull request.

## Alternatives

- Several behaviours on one element: an element that presses and edits text has no meaning, and each pair would need a rule for who takes the click and the keys. What is made of two is two elements, as in HTML.
- A `role` or another attribute, as ARIA's: a typo gives an element that does nothing, without a word, and a page's `role="button"` would start pressing in light, where Chrome's does not.
- An interface a program implements: open to a game's own controls, but it freezes what layout and paint ask of a control before the ten show what that is.

## Consequences

A program builds its controls on any element, and the kit can leave HTML. An element's tag no longer tells what it does, so code that asks for a tag to find a control is a bug from now on. Selectors that read a tag to match `:enabled` or `:optional` follow once they leave `ui/css`.
