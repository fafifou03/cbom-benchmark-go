package main

import (
	"crypto"
	"encoding/hex"
)

func ct06() {
	h := crypto.SHA256.New()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad")
}
