package main

import (
	"crypto/ed25519"
	"os"
	"strconv"
	"strings"
)

func a008_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a008_l07.txt"))))
	registry := map[int]func([]byte) ed25519.PrivateKey{32: ed25519.NewKeyFromSeed}
	key := registry[must(strconv.Atoi(value))](random(ed25519.SeedSize))
	pub := key.Public().(ed25519.PublicKey)
	sig := ed25519.Sign(key, message)
	check(ed25519.Verify(pub, message, sig))
	check(!ed25519.Verify(pub, changed, sig))
}
