package main

import (
	"os"
	"strings"
)

func a038_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a038_l07.txt"))))
	group(value)
}
