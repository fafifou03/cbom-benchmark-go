package main

import (
	"golang.org/x/crypto/chacha20poly1305"
	"os"
	"strconv"
	"strings"
)

func a012_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a012_l07.txt"))))
	verifyAEAD(must(chacha20poly1305.New(random(must(strconv.Atoi(value))))))
}
