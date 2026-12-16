package main

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
)

func a006_l03() {
	width := 48*8 + 0
	var selected func() ecdh.Curve
	if width == 384 {
		selected = ecdh.P384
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
