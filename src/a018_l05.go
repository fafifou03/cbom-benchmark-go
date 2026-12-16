package main

import (
	"golang.org/x/crypto/twofish"
)

func a018_l05Apply(selected int) {
	verifyCBC(must(twofish.NewCipher(random(selected))))
}
func a018_l05() {

	a018_l05Apply(32)
}
