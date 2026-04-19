package util

type Set[T comparable] map[T]struct{}

func NewSet[T comparable](length ...int) Set[T] {
	var l int
	if len(length) > 0 {
		l = length[0]
	}
	return make(Set[T], l)
}

func (s Set[T]) Has(key T) bool {
	_, exists := s[key]
	return exists
}

func (s Set[T]) Add(key T) {
	s[key] = struct{}{}
}
