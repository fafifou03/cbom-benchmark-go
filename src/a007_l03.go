package main

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
)

func a007_l03() {
	width := 31*8 + 7
	var selected func() ecdh.Curve
	if width == 255 {
		selected = ecdh.X25519
	} else {
		panic("Unsupported width")
	}
	curve := selected()
	a := must(curve.GenerateKey(rand.Reader))
	b := must(curve.GenerateKey(rand.Reader))
	x := must(a.ECDH(b.PublicKey()))
	y := must(b.ECDH(a.PublicKey()))
	check(len(x) > 0 && bytes.Equal(x, y))
}
