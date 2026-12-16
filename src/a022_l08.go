package main

func a022_l08Dispatch(resolve func() string) {
	selected := resolve()
	op022(selected)
}
func a022_l08() {

	a022_l08Dispatch(func() string { return "WHIRLPOOL" })
}
