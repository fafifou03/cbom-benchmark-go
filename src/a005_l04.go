package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
)

func a005_l04() {
	registry := map[int]func() elliptic.Curve{1: elliptic.P256}
	key := must(ecdsa.GenerateKey(registry[1](), rand.Reader))
	a, b := sha256.Sum256(message), sha256.Sum256(changed)
	sig := must(ecdsa.SignASN1(rand.Reader, key, a[:]))
	check(ecdsa.VerifyASN1(&key.PublicKey, a[:], sig))
	check(!ecdsa.VerifyASN1(&key.PublicKey, b[:], sig))
}
