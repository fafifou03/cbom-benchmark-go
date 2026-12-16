package main

import (
	"crypto/des"
)

func a024_l01() {

	verifyCBC(must(des.NewTripleDESCipher(random(24))))
}
