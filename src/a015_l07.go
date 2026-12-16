package main

import (
	"os"
	"strings"
)

func a015_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a015_l07.txt"))))
	op015(value)
}
