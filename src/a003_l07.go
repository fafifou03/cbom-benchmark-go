package main

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"os"
	"strconv"
	"strings"
)

func a003_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a003_l07.txt"))))
	key := must(rsa.GenerateKey(rand.Reader, must(strconv.Atoi(value))))
	sealed := must(rsa.EncryptOAEP(sha256.New(), rand.Reader, &key.PublicKey, message, nil))
	check(bytes.Equal(message, must(rsa.DecryptOAEP(sha256.New(), rand.Reader, key, sealed, nil))))
}
