// Package storage запись в список
package storage

import "demo/bin/bins"

type BinList struct {
	Bins []bins.Bin
}

func NewBinList() *BinList {
	return &BinList{
		Bins: []bins.Bin{},
	}
}
