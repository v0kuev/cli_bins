package main

import (
	"fmt"
	"time"
)

type Bin struct {
	id       string
	private  bool
	createAr time.Time
	name     string
}
type BinList struct {
	Bins []Bin
}

func newBin(id string, private bool, name string) *Bin {
	return &Bin{
		id:       id,
		private:  private,
		createAr: time.Now(),
		name:     name,
	}
}

func main() {
	fmt.Println(newBin("1", false, "Alex"))
}
