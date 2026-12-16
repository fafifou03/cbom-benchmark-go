package main

import (
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"os"
)

func ct17() {
	if os.Getenv("CT17_WIDE") == "1" {
		h := sha512.New()
		h.Write(message)
		check(hex.EncodeToString(h.Sum(nil)) == "ddaf35a193617abacc417349ae20413112e6fa4e89a97ea20a9eeee64b55d39a2192992a274fc1a836ba3c23a3feebbd454d4423643ce80e2a9ac94fa54ca49f")
	} else {
		h := sha256.New()
		h.Write(message)
		check(hex.EncodeToString(h.Sum(nil)) == "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad")
	}
}
