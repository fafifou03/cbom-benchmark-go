package main

func a035_l08Dispatch(resolve func() string) {
	selected := resolve()
	kem(selected)
}
func a035_l08() {

	a035_l08Dispatch(func() string { return "FrodoKEM-640-AES" })
}
