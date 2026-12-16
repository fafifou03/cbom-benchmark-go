package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
)

func padding(n int) []byte { return bytes.Repeat([]byte{byte(n)}, n) }
func ct09() {
	b := must(aes.NewCipher(random(16)))
	iv := random(16)
	n := b.BlockSize() - len(message)
	clear := append(bytes.Clone(message), padding(n)...)
	sealed := make([]byte, len(clear))
	cipher.NewCBCEncrypter(b, iv).CryptBlocks(sealed, clear)
	cipher.NewCBCDecrypter(b, iv).CryptBlocks(sealed, sealed)
	check(bytes.Equal(sealed, clear))
}
