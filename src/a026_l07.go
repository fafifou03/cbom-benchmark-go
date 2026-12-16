package main

import (
	"crypto/md5"
	"encoding/hex"
	"hash"
	"os"
	"strconv"
	"strings"
)

func a026_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a026_l07.txt"))))
	registry := map[int]func() hash.Hash{128: md5.New}
	h := registry[must(strconv.Atoi(value))]()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "900150983cd24fb0d6963f7d28e17f72")
}
