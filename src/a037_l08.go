package main

func a037_l08Dispatch(resolve func() string) {
	selected := resolve()
	sign(selected)
}
func a037_l08() {

	a037_l08Dispatch(func() string { return "Falcon-512" })
}
