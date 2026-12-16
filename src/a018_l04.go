package main

import (
	"golang.org/x/crypto/twofish"
)

func a018_l04() {
	registry := map[int]int{1: 32}
	verifyCBC(must(twofish.NewCipher(random(registry[1]))))
}
