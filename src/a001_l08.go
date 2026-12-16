package main

import (
	"crypto/aes"
)

func a001_l08Dispatch(resolve func() int) {
	selected := resolve()
	verifyCBC(must(aes.NewCipher(random(selected))))
}
func a001_l08() {

	a001_l08Dispatch(func() int { return 16 })
}
