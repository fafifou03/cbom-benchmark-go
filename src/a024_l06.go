package main

import (
	"crypto/des"
)

func a024_l06() {

	verifyCBC(must(des.NewTripleDESCipher(random(a024_l06Source()))))
}
