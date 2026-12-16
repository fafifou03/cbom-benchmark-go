package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"os"
	"strconv"
	"strings"
)

func a005_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a005_l07.txt"))))
	registry := map[int]func() elliptic.Curve{256: elliptic.P256}
	key := must(ecdsa.GenerateKey(registry[must(strconv.Atoi(value))](), rand.Reader))
	a, b := sha256.Sum256(message), sha256.Sum256(changed)
	sig := must(ecdsa.SignASN1(rand.Reader, key, a[:]))
	check(ecdsa.VerifyASN1(&key.PublicKey, a[:], sig))
	check(!ecdsa.VerifyASN1(&key.PublicKey, b[:], sig))
}
