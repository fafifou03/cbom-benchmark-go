package main

import (
	"bytes"
	"crypto/rc4"
	"os"
	"strconv"
	"strings"
)

func a025_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a025_l07.txt"))))
	key := random(must(strconv.Atoi(value)))
	sealed := make([]byte, len(message))
	must(rc4.NewCipher(key)).XORKeyStream(sealed, message)
	must(rc4.NewCipher(key)).XORKeyStream(sealed, sealed)
	check(bytes.Equal(sealed, message))
}
