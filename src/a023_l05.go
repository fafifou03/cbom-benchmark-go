package main

import (
	"crypto/des"
)

func a023_l05Apply(selected int) {
	verifyCBC(must(des.NewCipher(random(selected))))
}
func a023_l05() {

	a023_l05Apply(8)
}
