package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
)

func a004_l05Apply(selected int) {
	key := must(rsa.GenerateKey(rand.Reader, selected))
	a, b := sha256.Sum256(message), sha256.Sum256(changed)
	opts := &rsa.PSSOptions{SaltLength: 32, Hash: crypto.SHA256}
	sig := must(rsa.SignPSS(rand.Reader, key, crypto.SHA256, a[:], opts))
	check(rsa.VerifyPSS(&key.PublicKey, crypto.SHA256, a[:], sig, opts) == nil)
	check(rsa.VerifyPSS(&key.PublicKey, crypto.SHA256, b[:], sig, opts) != nil)
}
func a004_l05() {

	a004_l05Apply(4096)
}
