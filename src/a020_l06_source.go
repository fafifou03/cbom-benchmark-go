package main

import (
	"golang.org/x/crypto/ripemd160"
	"hash"
)

func a020_l06Source() func() hash.Hash { return ripemd160.New }
