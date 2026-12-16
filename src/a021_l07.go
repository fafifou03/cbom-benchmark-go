package main

import (
	"encoding/hex"
	"golang.org/x/crypto/blake2b"
	"hash"
	"os"
	"strconv"
	"strings"
)

func a021_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a021_l07.txt"))))
	registry := map[int]func([]byte) (hash.Hash, error){512: blake2b.New512}
	h := must(registry[must(strconv.Atoi(value))](nil))
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "ba80a53f981c4d0d6a2797b69f12f6e94c212f14685ac4b74b12bb6fdbffa2d17d87c5392aab792dc252d5de4533cc9518d38aa8dbf1925ab92386edd4009923")
}
