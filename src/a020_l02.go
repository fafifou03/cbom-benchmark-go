package main

import (
	"encoding/hex"
	"golang.org/x/crypto/ripemd160"
)

func a020_l02() {
	selected := ripemd160.New
	h := selected()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "8eb208f7e05d987a9b044a8e98c6b087f15a0bfc")
}
