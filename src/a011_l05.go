package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"hash"
)

func a011_l05Apply(selected func() hash.Hash) {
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
func a011_l05() {

	a011_l05Apply(sha256.New)
}
