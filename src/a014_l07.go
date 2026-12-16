package main

import (
	"os"
	"strings"
)

func a014_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a014_l07.txt"))))
	op014(value)
}
