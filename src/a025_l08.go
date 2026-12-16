package main

import (
	"bytes"
	"crypto/rc4"
)

func a025_l08Dispatch(resolve func() int) {
	selected := resolve()
	key := random(selected)
	sealed := make([]byte, len(message))
	must(rc4.NewCipher(key)).XORKeyStream(sealed, message)
	must(rc4.NewCipher(key)).XORKeyStream(sealed, sealed)
	check(bytes.Equal(sealed, message))
}
func a025_l08() {

	a025_l08Dispatch(func() int { return 16 })
}
