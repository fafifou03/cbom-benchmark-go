package main

import (
	"fmt"
	"os"
)

func main() {
	found := false
	for _, entry := range []struct {
		id  string
		run func()
	}{
		{"FP01", fp01},
		{"FP02", fp02},
		{"FP03", fp03},
		{"FP04", fp04},
		{"FP05", fp05},
		{"FP06", fp06},
		{"FP07", fp07},
		{"FP08", fp08},
		{"FP09", fp09},
		{"FP10", fp10},
	} {
		if len(os.Args) > 1 && entry.id != os.Args[1] {
			continue
		}
		entry.run()
		fmt.Println("PASS", entry.id)
		found = true
	}
	if !found {
		panic("Unknown case ID")
	}
}
