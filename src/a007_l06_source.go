package main

import (
	"crypto/ecdh"
)

func a007_l06Source() func() ecdh.Curve { return ecdh.X25519 }
