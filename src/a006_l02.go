package main

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
)

func a006_l02() {
	selected := ecdh.P384
	curve := selected()
	a := must(curve.GenerateKey(rand.Reader))
	b := must(curve.GenerateKey(rand.Reader))
	x := must(a.ECDH(b.PublicKey()))
	y := must(b.ECDH(a.PublicKey()))
	check(len(x) > 0 && bytes.Equal(x, y))
}
