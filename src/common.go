package main

import (
	"bytes"
	"crypto/cipher"
	"crypto/rand"
)

var message = []byte("abc")
var changed = []byte("abd")

func check(ok bool) {
	if !ok {
		panic("Unexpected result")
	}
}

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

func random(size int) []byte {
	data := make([]byte, size)
	if _, err := rand.Read(data); err != nil {
		panic(err)
	}
	return data
}

func verifyCBC(block cipher.Block) {
	n := block.BlockSize()
	iv := random(n)
	pad := n - len(message)%n
	clear := append(bytes.Clone(message), bytes.Repeat([]byte{byte(pad)}, pad)...)
	sealed := make([]byte, len(clear))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(sealed, clear)
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(sealed, sealed)
	check(bytes.Equal(clear, sealed) && bytes.Equal(message, sealed[:len(sealed)-pad]))
}

func verifyAEAD(a cipher.AEAD) {
	check(a.NonceSize() == 12 && a.Overhead() == 16)
	nonce := random(12)
	text := a.Seal(nil, nonce, message, nil)
	check(bytes.Equal(must(a.Open(nil, nonce, text, nil)), message))
	text[len(text)-1] ^= 1
	_, err := a.Open(nil, nonce, text, nil)
	check(err != nil)
}
