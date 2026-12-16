package main

import (
	"crypto/aes"
)

func a001_l05Apply(selected int) {
	verifyCBC(must(aes.NewCipher(random(selected))))
}
func a001_l05() {

	a001_l05Apply(16)
}
