package main

func a017_l08Dispatch(resolve func() string) {
	selected := resolve()
	op017(selected)
}
func a017_l08() {

	a017_l08Dispatch(func() string { return "SM4-CBC" })
}
