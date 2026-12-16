package main

func a032_l08Dispatch(resolve func() string) {
	selected := resolve()
	sign(selected)
}
func a032_l08() {

	a032_l08Dispatch(func() string { return "ML-DSA-65" })
}
