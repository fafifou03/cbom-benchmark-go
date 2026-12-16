package main

func a036_l08Dispatch(resolve func() string) {
	selected := resolve()
	kem(selected)
}
func a036_l08() {

	a036_l08Dispatch(func() string { return "HQC-128" })
}
