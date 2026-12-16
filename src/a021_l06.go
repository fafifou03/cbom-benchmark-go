package main

import (
	"encoding/hex"
)

func a021_l06() {

	h := must(a021_l06Source()(nil))
	h.Write(message)
	check(hex.EncodeToString(h.Sum(nil)) == "ba80a53f981c4d0d6a2797b69f12f6e94c212f14685ac4b74b12bb6fdbffa2d17d87c5392aab792dc252d5de4533cc9518d38aa8dbf1925ab92386edd4009923")
}
