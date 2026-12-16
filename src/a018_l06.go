package main

import (
	"golang.org/x/crypto/twofish"
)

func a018_l06() {

	verifyCBC(must(twofish.NewCipher(random(a018_l06Source()))))
}
