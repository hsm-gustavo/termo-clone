package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	if err := filterICF(); err != nil {
		log.Fatal(err)
	}
}

func filterICF() error {
	words, err := os.ReadFile("words")
	if err != nil {
		return err
	}

	allowed := make(map[string]struct{})
	for word := range strings.FieldsSeq(string(words)) {
		allowed[word] = struct{}{}
	}

	icf, err := os.Open("icf")
	if err != nil {
		return err
	}
	defer icf.Close()

	var output bytes.Buffer
	lines := bufio.NewScanner(icf)
	for line := 1; lines.Scan(); line++ {
		row := lines.Text()
		word, value, ok := strings.Cut(row, ",")
		if !ok || word == "" || value == "" {
			return fmt.Errorf("icf: linha %d inválida", line)
		}
		if _, ok := allowed[word]; ok {
			output.WriteString(row)
			output.WriteByte('\n')
		}
	}
	if err := lines.Err(); err != nil {
		return fmt.Errorf("ler icf: %w", err)
	}
	if output.Len() == 0 {
		return fmt.Errorf("nenhuma palavra em comum entre words e icf")
	}

	return os.WriteFile("internal/termo/icf-words.csv", output.Bytes(), 0644)
}
