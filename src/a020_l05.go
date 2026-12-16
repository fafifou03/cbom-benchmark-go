package main

import (
	"encoding/hex"
	"golang.org/x/crypto/ripemd160"
	"hash"
)

func a020_l05Apply(selected func() hash.Hash) {
	h := selected()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "8eb208f7e05d987a9b044a8e98c6b087f15a0bfc")
}
func a020_l05() {

	a020_l05Apply(ripemd160.New)
}
