package main

import (
	"os"
	"strings"
)

func a028_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a028_l07.txt"))))
	kem(value)
}
