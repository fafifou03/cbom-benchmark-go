package main

import (
	"crypto/sha1"
	"encoding/hex"
	"hash"
)

func a027_l03() {
	width := 20*8 + 0
	var selected func() hash.Hash
	if width == 160 {
		selected = sha1.New
	} else {
		panic("Unsupported width")
	}
	h := selected()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "a9993e364706816aba3e25717850c26c9cd0d89d")
}
