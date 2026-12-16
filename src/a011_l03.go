package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"hash"
)

func a011_l03() {
	width := 32*8 + 0
	var selected func() hash.Hash
	if width == 256 {
		selected = sha256.New
	} else {
		panic("Unsupported width")
	}
	key := random(32)
	mac := hmac.New(selected, key)
	mac.Write(message)
	a := mac.Sum(nil)
	mac.Reset()
	mac.Write(message)
	check(hmac.Equal(a, mac.Sum(nil)))
	mac.Reset()
	mac.Write(changed)
	check(!hmac.Equal(a, mac.Sum(nil)))
}
