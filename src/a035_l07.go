package main

import (
	"os"
	"strings"
)

func a035_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a035_l07.txt"))))
	kem(value)
}
