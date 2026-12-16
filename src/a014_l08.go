package main

func a014_l08Dispatch(resolve func() string) {
	selected := resolve()
	op014(selected)
}
func a014_l08() {

	a014_l08Dispatch(func() string { return "ARIA-256-CBC" })
}
