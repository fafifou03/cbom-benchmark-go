package main

import (
	"crypto/sha512"
	"encoding/hex"
	"hash"
)

func a010_l08Dispatch(resolve func() func() hash.Hash) {
	selected := resolve()
	h := selected()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "ddaf35a193617abacc417349ae20413112e6fa4e89a97ea20a9eeee64b55d39a2192992a274fc1a836ba3c23a3feebbd454d4423643ce80e2a9ac94fa54ca49f")
}
func a010_l08() {

	a010_l08Dispatch(func() func() hash.Hash { return sha512.New })
}
