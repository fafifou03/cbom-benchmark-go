package main

func a039_l08Dispatch(resolve func() string) {
	selected := resolve()
	group(selected)
}
func a039_l08() {

	a039_l08Dispatch(func() string { return "SecP256r1MLKEM768" })
}
