package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
)

func a005_l03() {
	width := 32*8 + 0
	var selected func() elliptic.Curve
	if width == 256 {
		selected = elliptic.P256
	} else {
		panic("Unsupported width")
	}
	key := must(ecdsa.GenerateKey(selected(), rand.Reader))
	a, b := sha256.Sum256(message), sha256.Sum256(changed)
	sig := must(ecdsa.SignASN1(rand.Reader, key, a[:]))
	check(ecdsa.VerifyASN1(&key.PublicKey, a[:], sig))
	check(!ecdsa.VerifyASN1(&key.PublicKey, b[:], sig))
}
