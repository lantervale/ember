// Package words lets lines break between the words of Thai, Lao, Khmer and Burmese, which are
// written with no spaces between them. Importing it has every ui Document of the program do so, as Chrome does;
// without it such a text breaks at its spaces alone, and may run past its box.
//
//	import _ "github.com/lantervale/ember/ui/words"
//
// It carries the lists of these words that Chrome has, about 530 KB, which other people hold the
// rights of: a program that imports it ships their notices, the LICENSE files beside this one.
package words

import (
	_ "embed"

	"github.com/lantervale/ember/internal/wordlist"
)

//go:generate go run ../../internal/wordlist/gen -out thai.trie -first 0x0E00 -sha256 3166abde40c0f44ab91c28f5ce96d7d1472cb7882e1c0bda0a72f8f69dba4274 -src https://raw.githubusercontent.com/unicode-org/icu/7ae7b156983474a52d99bb5c579106a99d02efb1/icu4c/source/data/brkitr/dictionaries/thaidict.txt
//go:generate go run ../../internal/wordlist/gen -out burmese.trie -first 0x1000 -sha256 61d8abc3d9102b2f9bf0c9f44db0d7ab89b18172d8cd26832e4c83174bd8673b -src https://raw.githubusercontent.com/unicode-org/icu/7ae7b156983474a52d99bb5c579106a99d02efb1/icu4c/source/data/brkitr/dictionaries/burmesedict.txt
//go:generate go run ../../internal/wordlist/gen -out lao.trie -first 0x0E80 -sha256 d2c4f10b0e80abaa59ef7dcdac0d1adedb785e2f4f40f4f7ff79f87e36bb55f2 -src https://raw.githubusercontent.com/unicode-org/icu/0e7b4428866f3133b4abba2d932ee3faa708db1d/icu4c/source/data/brkitr/dictionaries/laodict.txt
//go:generate go run ../../internal/wordlist/gen -out khmer.trie -first 0x1780 -sha256 d06150c5e27b1852f89198de7e84f5b71fb9250f0735acd6d0526f343226bed5 -src https://chromium.googlesource.com/chromium/deps/icu/+/a5e4892463cf0a74ad82131b0285ad3eb8b218f1/source/data/brkitr/dictionaries/khmerdict.txt?format=TEXT

var (
	//go:embed thai.trie
	thai []byte
	//go:embed burmese.trie
	burmese []byte
	//go:embed lao.trie
	lao []byte
	//go:embed khmer.trie
	khmer []byte
)

//nolint:gochecknoinits // registers the lists on import, as ui/svg does its format
func init() {
	wordlist.Carry(wordlist.New(wordlist.Thai, thai))
	wordlist.Carry(wordlist.New(wordlist.Lao, lao))
	wordlist.Carry(wordlist.New(wordlist.Khmer, khmer))
	wordlist.Carry(wordlist.New(wordlist.Burmese, burmese))
}
