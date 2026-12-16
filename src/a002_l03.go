package main

import (
	"crypto/aes"
	"crypto/cipher"
)

func a002_l03() {
	units := 16
	selected := units * 2
	verifyAEAD(must(cipher.NewGCM(must(aes.NewCipher(random(selected))))))
}
