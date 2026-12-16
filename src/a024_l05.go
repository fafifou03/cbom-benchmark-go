package main

import (
	"crypto/des"
)

func a024_l05Apply(selected int) {
	verifyCBC(must(des.NewTripleDESCipher(random(selected))))
}
func a024_l05() {

	a024_l05Apply(24)
}
