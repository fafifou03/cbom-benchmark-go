package main

import (
	"crypto/des"
)

func a023_l08Dispatch(resolve func() int) {
	selected := resolve()
	verifyCBC(must(des.NewCipher(random(selected))))
}
func a023_l08() {

	a023_l08Dispatch(func() int { return 8 })
}
