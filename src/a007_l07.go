package main

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"os"
	"strconv"
	"strings"
)

func a007_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a007_l07.txt"))))
	registry := map[int]func() ecdh.Curve{255: ecdh.X25519}
	curve := registry[must(strconv.Atoi(value))]()
	a := must(curve.GenerateKey(rand.Reader))
	b := must(curve.GenerateKey(rand.Reader))
	x := must(a.ECDH(b.PublicKey()))
	y := must(b.ECDH(a.PublicKey()))
	check(len(x) > 0 && bytes.Equal(x, y))
}
