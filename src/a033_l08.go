package main

func a033_l08Dispatch(resolve func() string) {
	selected := resolve()
	sign(selected)
}
func a033_l08() {

	a033_l08Dispatch(func() string { return "ML-DSA-87" })
}
