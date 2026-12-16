package main

import (
	"crypto/md5"
	"encoding/hex"
	"hash"
)

func a026_l05Apply(selected func() hash.Hash) {
	h := selected()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "900150983cd24fb0d6963f7d28e17f72")
}
func a026_l05() {

	a026_l05Apply(md5.New)
}
