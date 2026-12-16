package main

/*
#include <stdlib.h>
void bridge_start(void);
int bridge_block(const char *);
int bridge_group(const char *);
int bridge_kem(const char *);
int bridge_op013(const char *);
int bridge_op014(const char *);
int bridge_op015(const char *);
int bridge_op016(const char *);
int bridge_op017(const char *);
int bridge_op022(const char *);
int bridge_sign(const char *);
int bridge_reference(void);
int bridge_component(void);
int bridge_compare(void);
*/
import "C"
import "unsafe"

func start() { C.bridge_start() }

func block(input string) {
	text := C.CString(input)
	defer C.free(unsafe.Pointer(text))
	check(C.bridge_block(text) == 1)
}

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

func op013(input string) {
	text := C.CString(input)
	defer C.free(unsafe.Pointer(text))
	check(C.bridge_op013(text) == 1)
}

func op014(input string) {
	text := C.CString(input)
	defer C.free(unsafe.Pointer(text))
	check(C.bridge_op014(text) == 1)
}

func op015(input string) {
	text := C.CString(input)
	defer C.free(unsafe.Pointer(text))
	check(C.bridge_op015(text) == 1)
}

func op016(input string) {
	text := C.CString(input)
	defer C.free(unsafe.Pointer(text))
	check(C.bridge_op016(text) == 1)
}

func op017(input string) {
	text := C.CString(input)
	defer C.free(unsafe.Pointer(text))
	check(C.bridge_op017(text) == 1)
}

func op022(input string) {
	text := C.CString(input)
	defer C.free(unsafe.Pointer(text))
	check(C.bridge_op022(text) == 1)
}

func sign(input string) {
	text := C.CString(input)
	defer C.free(unsafe.Pointer(text))
	check(C.bridge_sign(text) == 1)
}

func reference() { check(C.bridge_reference() == 1) }

func component() { check(C.bridge_component() == 1) }

func compare() { check(C.bridge_compare() == 1) }
