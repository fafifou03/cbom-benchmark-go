package main

var options = struct {
	name string
	bits int
}{"AES/GCM", 256}

func fp10() {
	if 2+2 != 4 {
		panic("Unexpected count")
	}
}
