package main

import (
	"crypto/des"
)

func a023_l06() {

	verifyCBC(must(des.NewCipher(random(a023_l06Source()))))
}
