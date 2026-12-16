package main

import (
	"crypto/ed25519"
)

func a008_l05Apply(selected func([]byte) ed25519.PrivateKey) {
	key := selected(random(ed25519.SeedSize))
	pub := key.Public().(ed25519.PublicKey)
	sig := ed25519.Sign(key, message)
	check(ed25519.Verify(pub, message, sig))
	check(!ed25519.Verify(pub, changed, sig))
}
func a008_l05() {

	a008_l05Apply(ed25519.NewKeyFromSeed)
}
