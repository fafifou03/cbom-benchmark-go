package main

import (
	"encoding/hex"
	"golang.org/x/crypto/ripemd160"
	"hash"
)

func a020_l03() {
	width := 20*8 + 0
	var selected func() hash.Hash
	if width == 160 {
		selected = ripemd160.New
	} else {
		panic("Unsupported width")
	}
	h := selected()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "8eb208f7e05d987a9b044a8e98c6b087f15a0bfc")
}
