package main

import (
	"golang.org/x/crypto/blake2b"
	"hash"
)

func a021_l06Source() func([]byte) (hash.Hash, error) { return blake2b.New512 }
