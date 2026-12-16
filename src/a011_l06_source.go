package main

import (
	"crypto/sha256"
	"hash"
)

func a011_l06Source() func() hash.Hash { return sha256.New }
