package main

import (
	"crypto/sha512"
	"encoding/hex"
	"hash"
	"os"
	"strconv"
	"strings"
)

func a010_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a010_l07.txt"))))
	registry := map[int]func() hash.Hash{512: sha512.New}
	h := registry[must(strconv.Atoi(value))]()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "ddaf35a193617abacc417349ae20413112e6fa4e89a97ea20a9eeee64b55d39a2192992a274fc1a836ba3c23a3feebbd454d4423643ce80e2a9ac94fa54ca49f")
}
