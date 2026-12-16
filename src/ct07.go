package main

import (
	"crypto/aes"
)

func keySize() int { return 16 }
func ct07() {
	verifyCBC(must(aes.NewCipher(random(keySize()))))
}
