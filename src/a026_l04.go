package main

import (
	"crypto/md5"
	"encoding/hex"
	"hash"
)

func a026_l04() {
	registry := map[int]func() hash.Hash{1: md5.New}
	h := registry[1]()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "900150983cd24fb0d6963f7d28e17f72")
}
