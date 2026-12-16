package main

import (
	"crypto/md5"
	"encoding/hex"
)

func a026_l01() {

	h := md5.New()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "900150983cd24fb0d6963f7d28e17f72")
}
