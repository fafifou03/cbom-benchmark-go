package main

func a031_l08Dispatch(resolve func() string) {
	selected := resolve()
	sign(selected)
}
func a031_l08() {

	a031_l08Dispatch(func() string { return "ML-DSA-44" })
}
