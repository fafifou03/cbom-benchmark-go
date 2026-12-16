package main

import (
	"crypto/aes"
)

func a001_l01() {

	verifyCBC(must(aes.NewCipher(random(16))))
}
