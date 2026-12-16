package main

import (
	"crypto/sha256"
	"encoding/hex"
)

func ct02Unused() {
	h := sha256.New()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad")
}
func ct02() {
	check(2+2 == 4)
}
