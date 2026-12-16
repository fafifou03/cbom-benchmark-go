package main

import (
	"os"
	"strings"
)

func a031_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a031_l07.txt"))))
	sign(value)
}
