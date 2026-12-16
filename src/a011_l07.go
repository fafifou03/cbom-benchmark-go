package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"hash"
	"os"
	"strconv"
	"strings"
)

func a011_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a011_l07.txt"))))
	registry := map[int]func() hash.Hash{256: sha256.New}
	key := random(32)
	mac := hmac.New(registry[must(strconv.Atoi(value))], key)
	mac.Write(message)
	a := mac.Sum(nil)
	mac.Reset()
	mac.Write(message)
	check(hmac.Equal(a, mac.Sum(nil)))
	mac.Reset()
	mac.Write(changed)
	check(!hmac.Equal(a, mac.Sum(nil)))
}
