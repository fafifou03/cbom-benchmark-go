package main

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
)

func a003_l04() {
	registry := map[int]int{1: 2048}
	key := must(rsa.GenerateKey(rand.Reader, registry[1]))
	sealed := must(rsa.EncryptOAEP(sha256.New(), rand.Reader, &key.PublicKey, message, nil))
	check(bytes.Equal(message, must(rsa.DecryptOAEP(sha256.New(), rand.Reader, key, sealed, nil))))
}
