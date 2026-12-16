package main

import (
	"crypto/sha256"
	"encoding/hex"
	"hash"
)

func a009_l08Dispatch(resolve func() func() hash.Hash) {
	selected := resolve()
	h := selected()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad")
}
func a009_l08() {

	a009_l08Dispatch(func() func() hash.Hash { return sha256.New })
}
