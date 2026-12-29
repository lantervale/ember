# 0325. Lines break between words by Chrome's lists, imported where wanted

- Status: Accepted
- Date: 2026-12-29
- Area: rendering
- Owner: user

## Context

Thai, Lao, Khmer and Burmese are written with no spaces between their words. A line of them broke at its spaces alone, and ran past its box (#1630). Chrome finds the words in lists that come with ICU, the library it breaks lines with.

## Decision

- `import _ "github.com/lantervale/ember/ui/words"` has every Document of a program break such lines between words. A program without that line carries none of the lists.
- The lists are those inside Chrome 158, word for word: ICU's for Thai and Burmese, ICU 69.1's for Lao, Chromium's shortened one for Khmer. `go generate` makes them from the text files at the commits named in `ui/words/words.go`, their sums checked.
- They are kept as ICU's compact trie, about 530 KB for the four, and read by a reader of ours.
- Which words a text holds is chosen as ICU's `dictbe.cpp` chooses, after which `internal/wordlist` is written, with the two numbers that Chromium changes for Khmer.
- The notices of the lists stand beside them. A program that imports the package ships them.

## Alternatives

- ICU's own lists for Lao and Khmer: 460 KB more, and lines that differ from Chrome's in about half of 3,000 made Lao texts and two thirds of 3,000 Khmer ones.
- The system's own word finder: nothing to carry, but none on every system, and lines that may differ from Chrome's.
- An option of `ui.NewDocument`: each program would hand it on. `ui/svg` is asked for by import already.

## Consequences

On 12,345 made texts in the four languages the breaks are Chrome 158's, each one. In a box narrower than a word one difference is left: Chrome reads the text again from each line, and takes four letters or fewer at its end as one word. The words are those of lines alone: a double click still takes what lies between two spaces.
