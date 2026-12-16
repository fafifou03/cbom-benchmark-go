package main

import (
	"crypto/aes"
)

func a001_l04() {
	registry := map[int]int{1: 16}
	verifyCBC(must(aes.NewCipher(random(registry[1]))))
}
