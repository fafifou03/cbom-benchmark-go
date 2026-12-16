package main

import (
	"golang.org/x/crypto/chacha20poly1305"
)

func a012_l06() {

	verifyAEAD(must(chacha20poly1305.New(random(a012_l06Source()))))
}
