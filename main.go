package main

import (
	"bytes"
	"os"
)

type Word [5]rune

func main() {
	b, _ := os.ReadFile("lexico")
	var arr []Word
	for w := range bytes.FieldsSeq(b) {
		runes := []rune(string(w))

		if len(runes) == 5 {
			arr = append(arr, Word(runes))
		}
	}

	var buf bytes.Buffer

	for _, w := range arr {
		buf.WriteString(string(w[:]))
		buf.WriteByte('\n')
	}

	os.WriteFile("words", buf.Bytes(), 0644)
}
