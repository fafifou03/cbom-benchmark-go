package main

func a034_l08Dispatch(resolve func() string) {
	selected := resolve()
	sign(selected)
}
func a034_l08() {

	a034_l08Dispatch(func() string { return "SLH_DSA_PURE_SHA2_128S" })
}
