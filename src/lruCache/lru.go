package lrucache

import (
	"container/list"
	"sync"
)

type Item[K comparable, V Value] struct {
	key   K
	value V
}

type LRUCache[K comparable, V Value] struct {
	list     *list.List
	mu       sync.RWMutex
	items    map[K]*list.Element
	capacity int64 // how big the cache should be
	size     int64 // how much the cache currently has
}

func New[K comparable, V Value](capacity int64) Cache[K, V] {
	return &LRUCache[K, V]{
		capacity: capacity,
		size:     0,
		list:     list.New(),
		// TODO: Preallocate
		items: make(map[K]*list.Element),
	}
}

func (c *LRUCache[K, V]) Get(key K) (V, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	element := c.items[key]
	if element == nil {
		var zero V
		return zero, false
	}

	c.list.MoveToBack(element)

	return element.Value.(*Item[K, V]).value, true
}

func (c *LRUCache[K, V]) Put(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if element := c.items[key]; element != nil {
		// update the key
		item := element.Value.(*Item[K, V])
		item.value = value
		// every time an element is called, move it to the back
		c.list.MoveToBack(element)

		sizeDiff := value.Size() - item.value.Size()

		// add it to the cache size
		c.size += sizeDiff

		// check if size exceeds capacity
		c.checkCapacity()
	} else {
		// insert new item
		item := newItem(key, value)
		// since it's newly created and not called at all, move it to the front
		element := c.list.PushBack(item)
		// store it in map
		c.items[key] = element

		c.size += item.value.Size()

		// check if size exceeds capacity
		c.checkCapacity()
	}
}

func (c *LRUCache[K, V]) checkCapacity() {
	// if size has exceeded the capacity
	// evict elements until it goes below the allowed number
	for c.size > c.capacity {
		// remove the least recently used element
		deletedItem := c.list.Remove(c.list.Front()).(*Item[K, V])
		delete(c.items, deletedItem.key)

		// decrease the cache size
		c.size -= deletedItem.value.Size()
	}
}

func newItem[K comparable, V Value](key K, value V) *Item[K, V] {
	return &Item[K, V]{key, value}
}
