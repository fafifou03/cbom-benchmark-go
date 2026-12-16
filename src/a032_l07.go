package main

import (
	"os"
	"strings"
)

func a032_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a032_l07.txt"))))
	sign(value)
}
