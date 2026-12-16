package main

import (
	"crypto/sha1"
	"encoding/hex"
)

func a027_l01() {

	h := sha1.New()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "a9993e364706816aba3e25717850c26c9cd0d89d")
}
