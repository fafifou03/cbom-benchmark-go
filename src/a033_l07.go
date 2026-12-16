package main

import (
	"os"
	"strings"
)

func a033_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a033_l07.txt"))))
	sign(value)
}
