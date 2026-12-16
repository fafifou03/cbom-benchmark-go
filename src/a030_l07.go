package main

import (
	"os"
	"strings"
)

func a030_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a030_l07.txt"))))
	kem(value)
}
