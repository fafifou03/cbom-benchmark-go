package main

import (
	"os"
	"strings"
)

func a036_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a036_l07.txt"))))
	kem(value)
}
