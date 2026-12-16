package main

import (
	"os"
	"strings"
)

func a037_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a037_l07.txt"))))
	sign(value)
}
