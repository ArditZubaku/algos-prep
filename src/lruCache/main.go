package lrucache

import "fmt"

func Main() {
	cache := New[string, Integer](16)
	cache.Put("k1", Integer(123))
	cache.Put("k2", Integer(456))

	fmt.Println(cache.Get("k1"))
	fmt.Println(cache.Get("k2"))

	cache.Put("k3", Integer(789))
	fmt.Println(cache.Get("k3"))
	// This won't be there
	fmt.Println(cache.Get("k1"))
}
