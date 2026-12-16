package main

import _ "crypto/sha1"

func ct01() {
	if 2+2 != 4 {
		panic("Unexpected count")
	}
}
