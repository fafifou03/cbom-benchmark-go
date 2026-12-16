package main

import (
	"crypto/aes"
	"crypto/cipher"
)

func a002_l05Apply(selected int) {
	verifyAEAD(must(cipher.NewGCM(must(aes.NewCipher(random(selected))))))
}
func a002_l05() {

	a002_l05Apply(32)
}
