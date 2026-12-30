// Command gen makes the list of a script's words that package wordlist reads from ICU's text file
// of them: a word a line, a comment after #, and what follows a tab left out.
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

func main() {
	src := flag.String("src", "", "ICU's text file, a URL or a file")
	sum := flag.String("sha256", "", "the text file's sum")
	first := flag.Int("first", 0, "the character that a byte of 0 stands for")
	out := flag.String("out", "", "the file to write")
	flag.Parse()

	character := rune(*first) //nolint:gosec // the go:generate line's
	if err := run(*src, *sum, character, *out); err != nil {
		log.Fatal(err)
	}
}

func run(src, sum string, first rune, out string) error {
	text, err := read(src)
	if err != nil {
		return err
	}
	found := sha256.Sum256(text)
	if is := hex.EncodeToString(found[:]); is != sum {
		return fmt.Errorf("%s has the sum %s, not %s", src, is, sum)
	}

	words, err := lettersOf(wordsIn(text), first)
	if err != nil {
		return err
	}

	return os.WriteFile(out, makeTrie(words), 0o600)
}

func read(src string) ([]byte, error) {
	if !strings.HasPrefix(src, "https://") {
		return os.ReadFile(src)
	}

	answer, err := http.Get(src) //nolint:gosec,noctx // the address is the go:generate line's
	if err != nil {
		return nil, err
	}
	defer func() { _ = answer.Body.Close() }()
	if answer.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", src, answer.Status)
	}

	return io.ReadAll(plain(src, answer.Body))
}

// plain is the file that body holds, the answer of the server at src: Chromium's writes a file in
// base64.
func plain(src string, body io.Reader) io.Reader {
	if strings.HasSuffix(src, "?format=TEXT") {
		return base64.NewDecoder(base64.StdEncoding, body)
	}

	return body
}

// wordsIn are the words of an ICU text file.
func wordsIn(text []byte) []string {
	var words []string
	lines := bufio.NewScanner(bytes.NewReader(bytes.TrimPrefix(text, []byte("\ufeff"))))
	for lines.Scan() {
		line, _, _ := strings.Cut(lines.Text(), "#")
		word, _, _ := strings.Cut(line, "\t")
		if word = strings.TrimSpace(word); word != "" {
			words = append(words, word)
		}
	}

	return words
}

// lettersOf are words with a byte a character: how far it is from first, and the last two bytes for
// the two joiners.
func lettersOf(words []string, first rune) ([]string, error) {
	const nonJoiner, joiner = 0xfe, 0xff
	var written []string
	for _, word := range words {
		var letters []byte
		for _, r := range word {
			switch far := r - first; {
			case r == '\u200c':
				letters = append(letters, nonJoiner)
			case r == '\u200d':
				letters = append(letters, joiner)
			case far >= 0 && far < nonJoiner:
				letters = append(letters, byte(far))
			default:
				return nil, fmt.Errorf("%q: %U is not of the script", word, r)
			}
		}
		written = append(written, string(letters))
	}

	return written, nil
}
