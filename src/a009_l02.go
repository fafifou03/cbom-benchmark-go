package main

import (
	"crypto/sha256"
	"encoding/hex"
)

func a009_l02() {
	selected := sha256.New
	h := selected()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad")
}
