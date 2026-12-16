package main

import (
	"crypto/des"
)

func a024_l04() {
	registry := map[int]int{1: 24}
	verifyCBC(must(des.NewTripleDESCipher(random(registry[1]))))
}
