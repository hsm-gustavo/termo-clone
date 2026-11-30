package main

import (
	"fmt"
	"time"

	"github.com/hsm-gustavo/termo-clone/internal/termo"
)

func main() {
	fmt.Println(termo.DailyWord(time.Now()))
}
