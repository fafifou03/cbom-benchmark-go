package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"hash"
)

func a011_l04() {
	registry := map[int]func() hash.Hash{1: sha256.New}
	key := random(32)
	mac := hmac.New(registry[1], key)
	mac.Write(message)
	a := mac.Sum(nil)
	mac.Reset()
	mac.Write(message)
	check(hmac.Equal(a, mac.Sum(nil)))
	mac.Reset()
	mac.Write(changed)
	check(!hmac.Equal(a, mac.Sum(nil)))
}
