package main

import (
	"crypto/aes"
	"crypto/cipher"
)

func a002_l08Dispatch(resolve func() int) {
	selected := resolve()
	verifyAEAD(must(cipher.NewGCM(must(aes.NewCipher(random(selected))))))
}
func a002_l08() {

	a002_l08Dispatch(func() int { return 32 })
}
