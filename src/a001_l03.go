package main

import (
	"crypto/aes"
)

func a001_l03() {
	units := 8
	selected := units * 2
	verifyCBC(must(aes.NewCipher(random(selected))))
}
