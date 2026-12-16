package main

import (
	"golang.org/x/crypto/chacha20poly1305"
)

func a012_l05Apply(selected int) {
	verifyAEAD(must(chacha20poly1305.New(random(selected))))
}
func a012_l05() {

	a012_l05Apply(32)
}
