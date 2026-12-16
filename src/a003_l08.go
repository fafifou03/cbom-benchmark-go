package main

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
)

func a003_l08Dispatch(resolve func() int) {
	selected := resolve()
	key := must(rsa.GenerateKey(rand.Reader, selected))
	sealed := must(rsa.EncryptOAEP(sha256.New(), rand.Reader, &key.PublicKey, message, nil))
	check(bytes.Equal(message, must(rsa.DecryptOAEP(sha256.New(), rand.Reader, key, sealed, nil))))
}
func a003_l08() {

	a003_l08Dispatch(func() int { return 2048 })
}
