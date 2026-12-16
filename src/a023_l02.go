package main

import (
	"crypto/des"
)

func a023_l02() {
	selected := 8
	verifyCBC(must(des.NewCipher(random(selected))))
}
