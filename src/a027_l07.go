package main

import (
	"crypto/sha1"
	"encoding/hex"
	"hash"
	"os"
	"strconv"
	"strings"
)

func a027_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a027_l07.txt"))))
	registry := map[int]func() hash.Hash{160: sha1.New}
	h := registry[must(strconv.Atoi(value))]()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "a9993e364706816aba3e25717850c26c9cd0d89d")
}
