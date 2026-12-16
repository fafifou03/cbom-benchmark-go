package main

import (
	"crypto/des"
	"os"
	"strconv"
	"strings"
)

func a024_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a024_l07.txt"))))
	verifyCBC(must(des.NewTripleDESCipher(random(must(strconv.Atoi(value))))))
}
