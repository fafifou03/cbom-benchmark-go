package main

import (
	"golang.org/x/crypto/chacha20poly1305"
)

func a012_l03() {
	units := 16
	selected := units * 2
	verifyAEAD(must(chacha20poly1305.New(random(selected))))
}
