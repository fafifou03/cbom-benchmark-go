package main

func a013_l08Dispatch(resolve func() string) {
	selected := resolve()
	op013(selected)
}
func a013_l08() {

	a013_l08Dispatch(func() string { return "CAMELLIA-256-CBC" })
}
