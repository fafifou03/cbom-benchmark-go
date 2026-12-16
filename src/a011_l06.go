package main

import (
	"crypto/hmac"
)

func a011_l06() {

	key := random(32)
	mac := hmac.New(a011_l06Source(), key)
	mac.Write(message)
	a := mac.Sum(nil)
	mac.Reset()
	mac.Write(message)
	check(hmac.Equal(a, mac.Sum(nil)))
	mac.Reset()
	mac.Write(changed)
	check(!hmac.Equal(a, mac.Sum(nil)))
}
