package main

import (
	"crypto/md5"
	"encoding/hex"
)

func a026_l02() {
	selected := md5.New
	h := selected()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "900150983cd24fb0d6963f7d28e17f72")
}
