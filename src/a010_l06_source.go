package main

import (
	"crypto/sha512"
	"hash"
)

func a010_l06Source() func() hash.Hash { return sha512.New }
