package main

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
)

func a006_l08Dispatch(resolve func() func() ecdh.Curve) {
	selected := resolve()
	curve := selected()
	a := must(curve.GenerateKey(rand.Reader))
	b := must(curve.GenerateKey(rand.Reader))
	x := must(a.ECDH(b.PublicKey()))
	y := must(b.ECDH(a.PublicKey()))
	check(len(x) > 0 && bytes.Equal(x, y))
}
func a006_l08() {

	a006_l08Dispatch(func() func() ecdh.Curve { return ecdh.P384 })
}
