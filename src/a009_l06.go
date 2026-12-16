package main

import (
	"encoding/hex"
)

func a009_l06() {

	h := a009_l06Source()()
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad")
}
