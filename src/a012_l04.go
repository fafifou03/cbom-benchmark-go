package main

import (
	"golang.org/x/crypto/chacha20poly1305"
)

func a012_l04() {
	registry := map[int]int{1: 32}
	verifyAEAD(must(chacha20poly1305.New(random(registry[1]))))
}
