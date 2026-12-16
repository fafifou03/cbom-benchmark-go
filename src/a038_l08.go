package main

func a038_l08Dispatch(resolve func() string) {
	selected := resolve()
	group(selected)
}
func a038_l08() {

	a038_l08Dispatch(func() string { return "X25519MLKEM768" })
}
