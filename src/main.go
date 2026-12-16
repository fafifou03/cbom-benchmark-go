package main

import (
	"fmt"
	"os"
)

func main() {
	start()
	found := false
	for _, entry := range []struct {
		id  string
		run func()
	}{
		{"CT01", ct01},
		{"CT02", ct02},
		{"CT03", ct03},
		{"CT04", ct04},
		{"CT05", ct05},
		{"CT06", ct06},
		{"CT07", ct07},
		{"CT08", ct08},
		{"CT09", ct09},
		{"CT10", ct10},
		{"CT11", ct11},
		{"CT12", ct12},
		{"CT13", ct13},
		{"CT14", ct14},
		{"CT15", ct15},
		{"CT16", ct16},
		{"CT17", ct17},
		{"CT18", ct18},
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
