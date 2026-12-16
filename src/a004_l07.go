package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"os"
	"strconv"
	"strings"
)

func a004_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a004_l07.txt"))))
	key := must(rsa.GenerateKey(rand.Reader, must(strconv.Atoi(value))))
	a, b := sha256.Sum256(message), sha256.Sum256(changed)
	opts := &rsa.PSSOptions{SaltLength: 32, Hash: crypto.SHA256}
	sig := must(rsa.SignPSS(rand.Reader, key, crypto.SHA256, a[:], opts))
	check(rsa.VerifyPSS(&key.PublicKey, crypto.SHA256, a[:], sig, opts) == nil)
	check(rsa.VerifyPSS(&key.PublicKey, crypto.SHA256, b[:], sig, opts) != nil)
}
