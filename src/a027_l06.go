package main

import (
	"encoding/hex"
)

func a027_l06() {

	h := a027_l06Source()()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "a9993e364706816aba3e25717850c26c9cd0d89d")
}
