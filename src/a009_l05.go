package main

import (
	"crypto/sha256"
	"encoding/hex"
	"hash"
)

func a009_l05Apply(selected func() hash.Hash) {
	h := selected()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad")
}
func a009_l05() {

	a009_l05Apply(sha256.New)
}
