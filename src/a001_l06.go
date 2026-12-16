package main

import (
	"crypto/aes"
)

func a001_l06() {

	verifyCBC(must(aes.NewCipher(random(a001_l06Source()))))
}
