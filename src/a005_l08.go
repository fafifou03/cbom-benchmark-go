package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
)

func a005_l08Dispatch(resolve func() func() elliptic.Curve) {
	selected := resolve()
	key := must(ecdsa.GenerateKey(selected(), rand.Reader))
	a, b := sha256.Sum256(message), sha256.Sum256(changed)
	sig := must(ecdsa.SignASN1(rand.Reader, key, a[:]))
	check(ecdsa.VerifyASN1(&key.PublicKey, a[:], sig))
	check(!ecdsa.VerifyASN1(&key.PublicKey, b[:], sig))
}
func a005_l08() {

	a005_l08Dispatch(func() func() elliptic.Curve { return elliptic.P256 })
}
