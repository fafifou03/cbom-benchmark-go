package main

import (
	"crypto/sha1"
	"encoding/hex"
	"hash"
)

func a027_l08Dispatch(resolve func() func() hash.Hash) {
	selected := resolve()
	h := selected()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "a9993e364706816aba3e25717850c26c9cd0d89d")
}
func a027_l08() {

	a027_l08Dispatch(func() func() hash.Hash { return sha1.New })
}
