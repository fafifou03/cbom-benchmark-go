package main

func a040_l08Dispatch(resolve func() string) {
	selected := resolve()
	group(selected)
}
func a040_l08() {

	a040_l08Dispatch(func() string { return "SecP384r1MLKEM1024" })
}
