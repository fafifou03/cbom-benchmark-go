package main

import (
	"crypto/des"
)

func a023_l03() {
	units := 4
	selected := units * 2
	verifyCBC(must(des.NewCipher(random(selected))))
}
