package main

import (
	"fmt"

	"demo/bin/bins"
	"demo/bin/storage"
)

func main() {
	fmt.Println(bins.NewBin("1", false, "Alex"))
	fmt.Println(storage.NewBinList())
}
