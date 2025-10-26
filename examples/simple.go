package main

import (
	"fmt"

	hid "github.com/yashraj-n/human-readable-ids"
)

func main() {
	fmt.Println(hid.Generate(hid.DefaultConfig()))
}
