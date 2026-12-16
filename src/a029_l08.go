package main

func a029_l08Dispatch(resolve func() string) {
	selected := resolve()
	kem(selected)
}
func a029_l08() {

	a029_l08Dispatch(func() string { return "ML-KEM-768" })
}
