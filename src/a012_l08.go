package main

import (
	"golang.org/x/crypto/chacha20poly1305"
)

func a012_l08Dispatch(resolve func() int) {
	selected := resolve()
	verifyAEAD(must(chacha20poly1305.New(random(selected))))
}
func a012_l08() {

	a012_l08Dispatch(func() int { return 32 })
}
