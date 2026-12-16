package main

import (
	"os"
	"strings"
)

func a034_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a034_l07.txt"))))
	sign(value)
}
