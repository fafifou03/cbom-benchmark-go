package main

import (
	"golang.org/x/crypto/twofish"
)

func a018_l08Dispatch(resolve func() int) {
	selected := resolve()
	verifyCBC(must(twofish.NewCipher(random(selected))))
}
func a018_l08() {

	a018_l08Dispatch(func() int { return 32 })
}
