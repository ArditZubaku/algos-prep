package lfucache

import (
	"container/list"
	"sync"
)

type Item[K comparable, V Value] struct {
	key   K
	value V
	freq  int
}

type LFUCache[K comparable, V Value] struct {
	mu       sync.RWMutex
	capacity int64
	size     int64
	minFreq  int
	items    map[K]*list.Element
	freqs    map[int]*list.List
}

func New[K comparable, V Value](capacity int64) Cache[K, V] {
	return &LFUCache[K, V]{
		capacity: capacity,
		items:    make(map[K]*list.Element),
		freqs:    make(map[int]*list.List),
	}
}

// Get implements [Cache].
func (c *LFUCache[K, V]) Get(key K) (V, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	element, ok := c.items[key]
	if !ok {
		var zero V
		return zero, false
	}

	item := element.Value.(*Item[K, V])
	c.bumpFrequency(key, item, element)

	return item.value, true
}

// Put implements [Cache].
func (c *LFUCache[K, V]) Put(key K, value V) {
	if c.capacity == 0 {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	// update existing item
	if element, ok := c.items[key]; ok {
		item := element.Value.(*Item[K, V])

		// update item value
		item.value = value

		// update cache size
		c.size += value.Size() - item.value.Size()

		c.bumpFrequency(key, item, element)
		c.evictIfNeeded()

		return
	} else {
		// insert a new item
		item := &Item[K, V]{
			key:   key,
			value: value,
			freq:  1, // it's just being created
		}

		// every new item starts at frequency 1
		// create the freqList of frequency 1
		if c.freqs[1] == nil {
			c.freqs[1] = list.New()
		}

		// add the item to its list and store it in map
		element := c.freqs[1].PushBack(item)
		c.items[key] = element

		c.minFreq = 1
		c.size += value.Size()

		c.evictIfNeeded()
	}
}

func (c *LFUCache[K, V]) bumpFrequency(key K, item *Item[K, V], element *list.Element) {
	oldFreq := item.freq

	// remove from old frequency freqList
	freqList := c.freqs[oldFreq]
	freqList.Remove(element)

	if oldFreq == c.minFreq && freqList.Len() == 0 {
		c.minFreq++
	}

	// increase frequency of the item
	item.freq++

	// if a list doesn't exist for that frequency
	if c.freqs[item.freq] == nil {
		// create it
		c.freqs[item.freq] = list.New()
	}

	// add the item to the new frequency list
	newElement := c.freqs[item.freq].PushBack(item)
	// keep track of it in the map
	c.items[key] = newElement
}

func (c *LFUCache[K, V]) evictIfNeeded() {
	for c.size > c.capacity {
		// evict from the lowest frequency list
		freqList := c.freqs[c.minFreq]

		// the list could be empty
		front := freqList.Front()
		if front == nil {
			return
		}
		freqList.Remove(front)

		item := front.Value.(*Item[K, V])
		delete(c.items, item.key)

		c.size -= item.value.Size()
	}
}
