package main

import (
	"golang.org/x/crypto/twofish"
)

func a018_l03() {
	units := 16
	selected := units * 2
	verifyCBC(must(twofish.NewCipher(random(selected))))
}
