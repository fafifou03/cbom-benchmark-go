package main

func encryptAES(n int) int { return n + 1 }
func fp04() {
	if encryptAES(3) != 4 {
		panic("Unexpected count")
	}
}
