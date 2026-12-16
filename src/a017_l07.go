package main

import (
	"os"
	"strings"
)

func a017_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a017_l07.txt"))))
	op017(value)
}
