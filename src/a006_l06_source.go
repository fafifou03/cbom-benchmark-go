package main

import (
	"crypto/ecdh"
)

func a006_l06Source() func() ecdh.Curve { return ecdh.P384 }
