package main

import (
	"encoding/hex"
)

func a020_l06() {

	h := a020_l06Source()()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "8eb208f7e05d987a9b044a8e98c6b087f15a0bfc")
}
