package lrucache

import "unsafe"

type Integer int

func (i Integer) Size() int64 {
	return int64(unsafe.Sizeof(i))
}
