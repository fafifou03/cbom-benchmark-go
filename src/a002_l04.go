package main

import (
	"crypto/aes"
	"crypto/cipher"
)

func a002_l04() {
	registry := map[int]int{1: 32}
	verifyAEAD(must(cipher.NewGCM(must(aes.NewCipher(random(registry[1]))))))
}
