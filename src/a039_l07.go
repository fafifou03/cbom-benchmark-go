package main

import (
	"os"
	"strings"
)

func a039_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a039_l07.txt"))))
	group(value)
}
