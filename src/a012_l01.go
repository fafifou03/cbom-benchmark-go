package main

import (
	"golang.org/x/crypto/chacha20poly1305"
)

func a012_l01() {

	verifyAEAD(must(chacha20poly1305.New(random(32))))
}
