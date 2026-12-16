package main

import (
	"crypto/ed25519"
)

func a008_l03() {
	width := 4*8 + 0
	var selected func([]byte) ed25519.PrivateKey
	if width == 32 {
		selected = ed25519.NewKeyFromSeed
	} else {
		panic("Unsupported width")
	}
	key := selected(random(ed25519.SeedSize))
	pub := key.Public().(ed25519.PublicKey)
	sig := ed25519.Sign(key, message)
	check(ed25519.Verify(pub, message, sig))
	check(!ed25519.Verify(pub, changed, sig))
}
