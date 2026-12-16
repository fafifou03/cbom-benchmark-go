package main

import (
	"crypto/md5"
	"encoding/hex"
	"hash"
)

func a026_l03() {
	width := 16*8 + 0
	var selected func() hash.Hash
	if width == 128 {
		selected = md5.New
	} else {
		panic("Unsupported width")
	}
	h := selected()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "900150983cd24fb0d6963f7d28e17f72")
}
