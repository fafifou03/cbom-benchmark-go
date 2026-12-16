package main

import (
	"crypto/des"
)

func a024_l08Dispatch(resolve func() int) {
	selected := resolve()
	verifyCBC(must(des.NewTripleDESCipher(random(selected))))
}
func a024_l08() {

	a024_l08Dispatch(func() int { return 24 })
}
