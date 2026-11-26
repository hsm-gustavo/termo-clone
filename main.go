package main

import (
	"fmt"
	"os"
)

func main() {
	b, _ := os.ReadFile("lexico")
	fmt.Println(string(b))
}
