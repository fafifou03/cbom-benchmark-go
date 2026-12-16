package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"hash"
)

func a011_l08Dispatch(resolve func() func() hash.Hash) {
	selected := resolve()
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
func a011_l08() {

	a011_l08Dispatch(func() func() hash.Hash { return sha256.New })
}
