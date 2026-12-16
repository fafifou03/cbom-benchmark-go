package main

import (
	"os"
	"strings"
)

func a019_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a019_l07.txt"))))
	block(value)
}
