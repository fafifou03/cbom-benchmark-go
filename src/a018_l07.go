package main

import (
	"golang.org/x/crypto/twofish"
	"os"
	"strconv"
	"strings"
)

func a018_l07() {
	value := strings.TrimSpace(string(must(os.ReadFile("config/a018_l07.txt"))))
	verifyCBC(must(twofish.NewCipher(random(must(strconv.Atoi(value))))))
}
