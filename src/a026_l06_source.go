package main

import (
	"crypto/md5"
	"hash"
)

func a026_l06Source() func() hash.Hash { return md5.New }
