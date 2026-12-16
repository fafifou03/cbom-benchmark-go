package main

import (
	"crypto/aes"
)

func a001_l02() {
	selected := 16
	verifyCBC(must(aes.NewCipher(random(selected))))
}
