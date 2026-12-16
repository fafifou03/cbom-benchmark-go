package main

func a028_l08Dispatch(resolve func() string) {
	selected := resolve()
	kem(selected)
}
func a028_l08() {

	a028_l08Dispatch(func() string { return "ML-KEM-512" })
}
