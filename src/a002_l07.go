package main

import (
	"crypto/aes"
	"crypto/cipher"
	"os"
	"strconv"
	"strings"
)

func a002_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a002_l07.txt"))))
	verifyAEAD(must(cipher.NewGCM(must(aes.NewCipher(random(must(strconv.Atoi(value))))))))
}
