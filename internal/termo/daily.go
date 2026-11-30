package termo

import (
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"strings"
	"time"
)

//go:embed icf-words.csv
var dictionary string

var entries = strings.Split(strings.TrimSuffix(dictionary, "\n"), "\n")

// DailyWord returns the answer for the UTC calendar date of now.
func DailyWord(now time.Time) string {
	date := now.UTC().Format(time.DateOnly)
	digest := sha256.Sum256([]byte(date))
	index := binary.BigEndian.Uint64(digest[:8]) % uint64(len(entries))
	word, _, _ := strings.Cut(entries[index], ",")
	return word
}

var allowedGuesses = func() map[string]struct{} {
	words := make(map[string]struct{}, len(entries))
	for _, entry := range entries {
		word, _, _ := strings.Cut(entry, ",")
		words[Normalize(word)] = struct{}{}
	}
	return words
}()

var accents = strings.NewReplacer(
	"á", "A", "à", "A", "â", "A", "ã", "A", "ä", "A",
	"é", "E", "ê", "E", "è", "E", "ë", "E",
	"í", "I", "ì", "I", "î", "I", "ï", "I",
	"ó", "O", "ô", "O", "õ", "O", "ò", "O", "ö", "O",
	"ú", "U", "ù", "U", "û", "U", "ü", "U", "ç", "C",
)

func Normalize(word string) string {
	return strings.ToUpper(accents.Replace(strings.ToLower(word)))
}

func ValidGuess(word string) bool {
	_, ok := allowedGuesses[Normalize(word)]
	return ok
}
