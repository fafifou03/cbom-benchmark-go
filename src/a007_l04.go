package main

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
)

func a007_l04() {
	registry := map[int]func() ecdh.Curve{1: ecdh.X25519}
	curve := registry[1]()
	a := must(curve.GenerateKey(rand.Reader))
	b := must(curve.GenerateKey(rand.Reader))
	x := must(a.ECDH(b.PublicKey()))
	y := must(b.ECDH(a.PublicKey()))
	check(len(x) > 0 && bytes.Equal(x, y))
}
