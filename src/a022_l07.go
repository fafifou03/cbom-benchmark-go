package main

import (
	"os"
	"strings"
)

func a022_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a022_l07.txt"))))
	op022(value)
}
