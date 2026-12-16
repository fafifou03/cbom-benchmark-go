package main

import (
	"crypto/aes"
	"crypto/cipher"
)

func a002_l06() {

	verifyAEAD(must(cipher.NewGCM(must(aes.NewCipher(random(a002_l06Source()))))))
}
