package main

func a015_l08Dispatch(resolve func() string) {
	selected := resolve()
	op015(selected)
}
func a015_l08() {

	a015_l08Dispatch(func() string { return "SM2" })
}
