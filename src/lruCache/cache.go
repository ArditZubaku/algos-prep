package lrucache

type Cache[K comparable, V Value] interface {
	Get(K) (V, bool)
	Put(K, V)
}

type Value interface {
	Size() int64
}
