package main

import (
	"encoding/hex"
	"golang.org/x/crypto/ripemd160"
	"hash"
)

func a020_l08Dispatch(resolve func() func() hash.Hash) {
	selected := resolve()
	h := selected()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "8eb208f7e05d987a9b044a8e98c6b087f15a0bfc")
}
func a020_l08() {

	a020_l08Dispatch(func() func() hash.Hash { return ripemd160.New })
}
