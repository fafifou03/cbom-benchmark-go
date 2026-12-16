package main

import (
	"bytes"
	"crypto/rc4"
)

func a025_l03() {
	units := 8
	selected := units * 2
	key := random(selected)
	sealed := make([]byte, len(message))
	must(rc4.NewCipher(key)).XORKeyStream(sealed, message)
	must(rc4.NewCipher(key)).XORKeyStream(sealed, sealed)
	check(bytes.Equal(sealed, message))
}
