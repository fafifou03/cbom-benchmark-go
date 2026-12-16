package main

import (
	"encoding/hex"
	"golang.org/x/crypto/ripemd160"
	"hash"
	"os"
	"strconv"
	"strings"
)

func a020_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a020_l07.txt"))))
	registry := map[int]func() hash.Hash{160: ripemd160.New}
	h := registry[must(strconv.Atoi(value))]()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "8eb208f7e05d987a9b044a8e98c6b087f15a0bfc")
}
