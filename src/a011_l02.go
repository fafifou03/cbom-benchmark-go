package main

import (
	"crypto/hmac"
	"crypto/sha256"
)

func a011_l02() {
	selected := sha256.New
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
