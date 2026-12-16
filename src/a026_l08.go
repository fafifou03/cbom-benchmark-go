package main

import (
	"crypto/md5"
	"encoding/hex"
	"hash"
)

func a026_l08Dispatch(resolve func() func() hash.Hash) {
	selected := resolve()
	h := selected()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "900150983cd24fb0d6963f7d28e17f72")
}
func a026_l08() {

	a026_l08Dispatch(func() func() hash.Hash { return md5.New })
}
