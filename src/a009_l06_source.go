package main

import (
	"crypto/sha256"
	"hash"
)

func a009_l06Source() func() hash.Hash { return sha256.New }
