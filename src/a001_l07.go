package main

import (
	"crypto/aes"
	"os"
	"strconv"
	"strings"
)

func a001_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a001_l07.txt"))))
	verifyCBC(must(aes.NewCipher(random(must(strconv.Atoi(value))))))
}
