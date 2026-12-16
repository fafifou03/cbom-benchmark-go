package main

import (
	"crypto/des"
	"os"
	"strconv"
	"strings"
)

func a023_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a023_l07.txt"))))
	verifyCBC(must(des.NewCipher(random(must(strconv.Atoi(value))))))
}
