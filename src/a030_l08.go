package main

func a030_l08Dispatch(resolve func() string) {
	selected := resolve()
	kem(selected)
}
func a030_l08() {

	a030_l08Dispatch(func() string { return "ML-KEM-1024" })
}
