package main

func a016_l08Dispatch(resolve func() string) {
	selected := resolve()
	op016(selected)
}
func a016_l08() {

	a016_l08Dispatch(func() string { return "SM3" })
}
