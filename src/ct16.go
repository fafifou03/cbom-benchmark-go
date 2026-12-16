package main

import (
	"crypto/sha256"
	"crypto/sha512"
)

func ct16() {
	first := sha256.Sum256(message)
	result := sha512.Sum512(first[:])
	check(len(result) == 64)
}
