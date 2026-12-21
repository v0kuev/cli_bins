// Package bins управление списками
package bins

import "time"

type Bin struct {
	id        string
	private   bool
	createdAt time.Time
	name      string
}
type BinList struct {
	Bins []Bin
}

func NewBin(id string, private bool, name string) *Bin {
	return &Bin{
		id:        id,
		private:   private,
		createdAt: time.Now(),
		name:      name,
	}
}

func NewBinList() *BinList {
	return &BinList{
		Bins: []Bin{},
	}
}
