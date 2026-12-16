package main

import (
	"crypto/des"
)

func a023_l04() {
	registry := map[int]int{1: 8}
	verifyCBC(must(des.NewCipher(random(registry[1]))))
}
