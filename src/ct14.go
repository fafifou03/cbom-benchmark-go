package main

import (
	"crypto/sha256"
	"encoding/hex"
	"hash"
	"os"
	"strconv"
	"strings"
)

func ct14() {
	bits := must(strconv.Atoi(strings.TrimSpace(string(must(os.ReadFile("config/ct14.txt"))))))
	registry := map[int]func() hash.Hash{256: sha256.New}
	h := registry[bits]()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad")
}
