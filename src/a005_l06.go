package main

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
)

func a005_l06() {

	key := must(ecdsa.GenerateKey(a005_l06Source()(), rand.Reader))
	a, b := sha256.Sum256(message), sha256.Sum256(changed)
	sig := must(ecdsa.SignASN1(rand.Reader, key, a[:]))
	check(ecdsa.VerifyASN1(&key.PublicKey, a[:], sig))
	check(!ecdsa.VerifyASN1(&key.PublicKey, b[:], sig))
}
