package main

import (
	"fmt"
	"time"
)

type Bin struct {
	id        string
	private   bool
	createdAt time.Time
	name      string
}
type BinList struct {
	Bins []Bin
}

func newBin(id string, private bool, name string) *Bin {
	return &Bin{
		id:        id,
		private:   private,
		createdAt: time.Now(),
		name:      name,
	}
}

func newBinList() *BinList {
	return &BinList{
		Bins: []Bin{},
	}
}

func main() {
	fmt.Println(newBin("1", false, "Alex"))
	fmt.Println(newBinList())
}
