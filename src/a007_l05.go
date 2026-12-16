package main

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
)

func a007_l05Apply(selected func() ecdh.Curve) {
	curve := selected()
	a := must(curve.GenerateKey(rand.Reader))
	b := must(curve.GenerateKey(rand.Reader))
	x := must(a.ECDH(b.PublicKey()))
	y := must(b.ECDH(a.PublicKey()))
	check(len(x) > 0 && bytes.Equal(x, y))
}
func a007_l05() {

	a007_l05Apply(ecdh.X25519)
}
