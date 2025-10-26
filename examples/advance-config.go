package main

import (
	"fmt"

	hid "github.com/yashraj-n/human-readable-ids"
)

func main() {
	config := hid.Config{
		NounsLength:      4,
		AdjectivesLength: 4,
		Prefix:           func() string { return "meow" },
		Suffix:           func() string { return "ee" },
		Seprator:         ",",
	}

	fmt.Println(hid.Generate(&config))
}
