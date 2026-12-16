package main

import (
	"crypto/aes"
	"crypto/cipher"
)

func a002_l02() {
	selected := 32
	verifyAEAD(must(cipher.NewGCM(must(aes.NewCipher(random(selected))))))
}
