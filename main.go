package main

import (
	"fmt"

	"demo/bin/bins"
)

func main() {
	fmt.Println(bins.NewBin("1", false, "Alex"))
	fmt.Println(bins.NewBinList())
}
