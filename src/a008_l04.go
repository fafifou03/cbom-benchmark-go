package main

import (
	"crypto/ed25519"
)

func a008_l04() {
	registry := map[int]func([]byte) ed25519.PrivateKey{1: ed25519.NewKeyFromSeed}
	key := registry[1](random(ed25519.SeedSize))
	pub := key.Public().(ed25519.PublicKey)
	sig := ed25519.Sign(key, message)
	check(ed25519.Verify(pub, message, sig))
	check(!ed25519.Verify(pub, changed, sig))
}
