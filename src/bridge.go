package main

/*
#include <stdlib.h>
void bridge_start(void);
int bridge_group(const char *);
int bridge_kem(const char *);
int bridge_reference(void);
int bridge_component(void);
int bridge_compare(void);
*/
import "C"
import "unsafe"

func start() { C.bridge_start() }

func group(input string) {
	text := C.CString(input)
	defer C.free(unsafe.Pointer(text))
	check(C.bridge_group(text) == 1)
}

func kem(input string) {
	text := C.CString(input)
	defer C.free(unsafe.Pointer(text))
	check(C.bridge_kem(text) == 1)
}

func reference() { check(C.bridge_reference() == 1) }

func component() { check(C.bridge_component() == 1) }

func compare() { check(C.bridge_compare() == 1) }
