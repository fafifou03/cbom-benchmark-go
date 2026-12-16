package main

import (
	"os"
	"strings"
)

func a029_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a029_l07.txt"))))
	kem(value)
}
