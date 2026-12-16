package main

import (
	"crypto/sha1"
	"hash"
)

func a027_l06Source() func() hash.Hash { return sha1.New }
