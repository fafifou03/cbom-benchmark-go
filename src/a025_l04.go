package main

import (
	"bytes"
	"crypto/rc4"
)

func a025_l04() {
	registry := map[int]int{1: 16}
	key := random(registry[1])
	sealed := make([]byte, len(message))
	must(rc4.NewCipher(key)).XORKeyStream(sealed, message)
	must(rc4.NewCipher(key)).XORKeyStream(sealed, sealed)
	check(bytes.Equal(sealed, message))
}
