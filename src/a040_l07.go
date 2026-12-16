package main

import (
	"os"
	"strings"
)

func a040_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a040_l07.txt"))))
	group(value)
}
