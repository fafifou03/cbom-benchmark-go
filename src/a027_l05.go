package main

import (
	"crypto/sha1"
	"encoding/hex"
	"hash"
)

func a027_l05Apply(selected func() hash.Hash) {
	h := selected()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "a9993e364706816aba3e25717850c26c9cd0d89d")
}
func a027_l05() {

	a027_l05Apply(sha1.New)
}
