package main

import (
	"os"
	"strings"
)

func a013_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a013_l07.txt"))))
	op013(value)
}
