package main

import (
	"golang.org/x/crypto/twofish"
)

func a018_l02() {
	selected := 32
	verifyCBC(must(twofish.NewCipher(random(selected))))
}
