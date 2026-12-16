package main

type RSA struct{ count int }

func fp03() {
	if (RSA{4}).count != 4 {
		panic("Unexpected count")
	}
}
