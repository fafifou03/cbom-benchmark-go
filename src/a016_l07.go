package main

import (
	"os"
	"strings"
)

func a016_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a016_l07.txt"))))
	op016(value)
}
