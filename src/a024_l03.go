package main

import (
	"crypto/des"
)

func a024_l03() {
	units := 12
	selected := units * 2
	verifyCBC(must(des.NewTripleDESCipher(random(selected))))
}
