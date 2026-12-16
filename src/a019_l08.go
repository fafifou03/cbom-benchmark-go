package main

func a019_l08Dispatch(resolve func() string) {
	selected := resolve()
	block(selected)
}
func a019_l08() {

	a019_l08Dispatch(func() string { return "SERPENT256" })
}
