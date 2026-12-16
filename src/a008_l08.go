package main

import (
	"crypto/ed25519"
)

func a008_l08Dispatch(resolve func() func([]byte) ed25519.PrivateKey) {
	selected := resolve()
	key := selected(random(ed25519.SeedSize))
	pub := key.Public().(ed25519.PublicKey)
	sig := ed25519.Sign(key, message)
	check(ed25519.Verify(pub, message, sig))
	check(!ed25519.Verify(pub, changed, sig))
}
func a008_l08() {

	a008_l08Dispatch(func() func([]byte) ed25519.PrivateKey { return ed25519.NewKeyFromSeed })
}
