package main

import (
	"crypto/aes"
	"crypto/cipher"
)

func a002_l01() {

	verifyAEAD(must(cipher.NewGCM(must(aes.NewCipher(random(32))))))
}
