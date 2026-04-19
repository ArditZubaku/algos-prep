package lfucache

import (
	"fmt"
)

func Main() {
	cache := New[string, Integer](16)
	cache.Put("k1", 1)
	cache.Put("k2", 2)
	cache.Get("k1")              // freq(k1)=2
	cache.Put("k3", 3)           // evicts k2 (freq=1, least used)
	fmt.Println(cache.Get("k1")) // true
	fmt.Println(cache.Get("k2")) // false
	fmt.Println(cache.Get("k3")) // true
}
