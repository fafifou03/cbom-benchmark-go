package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
)

func mode() func(cipher.Block, []byte) cipher.BlockMode { return cipher.NewCBCEncrypter }
func ct08() {
	b := must(aes.NewCipher(random(16)))
	iv := random(16)
	n := b.BlockSize() - len(message)
	clear := append(bytes.Clone(message), bytes.Repeat([]byte{byte(n)}, n)...)
	sealed := make([]byte, len(clear))
	mode()(b, iv).CryptBlocks(sealed, clear)
	cipher.NewCBCDecrypter(b, iv).CryptBlocks(sealed, sealed)
	check(bytes.Equal(sealed, clear))
}
