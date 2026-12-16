package main

import (
	"crypto/des"
)

func a023_l01() {

	verifyCBC(must(des.NewCipher(random(8))))
}
