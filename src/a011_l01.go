package main

import (
	"crypto/hmac"
	"crypto/sha256"
)

func a011_l01() {

	key := random(32)
	mac := hmac.New(sha256.New, key)
	mac.Write(message)
	a := mac.Sum(nil)
	mac.Reset()
	mac.Write(message)
	check(hmac.Equal(a, mac.Sum(nil)))
	mac.Reset()
	mac.Write(changed)
	check(!hmac.Equal(a, mac.Sum(nil)))
}
