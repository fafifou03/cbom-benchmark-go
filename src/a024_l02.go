package main

import (
	"crypto/des"
)

func a024_l02() {
	selected := 24
	verifyCBC(must(des.NewTripleDESCipher(random(selected))))
}
