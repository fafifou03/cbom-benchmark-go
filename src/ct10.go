package main

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
)

func ct10() {
	curve := ecdh.X25519()
	a := must(curve.GenerateKey(rand.Reader))
	b := must(curve.GenerateKey(rand.Reader))
	x := must(a.ECDH(b.PublicKey()))
	y := must(b.ECDH(a.PublicKey()))
	check(len(x) > 0 && bytes.Equal(x, y))
	kem("ML-KEM-768")
}
