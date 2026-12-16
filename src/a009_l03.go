package main

import (
	"crypto/sha256"
	"encoding/hex"
	"hash"
)

func a009_l03() {
	width := 32*8 + 0
	var selected func() hash.Hash
	if width == 256 {
		selected = sha256.New
	} else {
		panic("Unsupported width")
	}
	h := selected()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad")
}
