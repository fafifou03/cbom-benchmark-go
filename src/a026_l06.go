package main

import (
	"encoding/hex"
)

func a026_l06() {

	h := a026_l06Source()()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "900150983cd24fb0d6963f7d28e17f72")
}
