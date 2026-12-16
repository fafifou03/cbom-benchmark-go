package main

import (
	"golang.org/x/crypto/twofish"
)

func a018_l01() {

	verifyCBC(must(twofish.NewCipher(random(32))))
}
