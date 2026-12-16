package main

import (
	"crypto/ed25519"
)

func a008_l06Source() func([]byte) ed25519.PrivateKey { return ed25519.NewKeyFromSeed }
