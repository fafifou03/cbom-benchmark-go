package main

import (
	"crypto/sha1"
	"encoding/hex"
	"hash"
)

func a027_l04() {
	registry := map[int]func() hash.Hash{1: sha1.New}
	h := registry[1]()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "a9993e364706816aba3e25717850c26c9cd0d89d")
}
