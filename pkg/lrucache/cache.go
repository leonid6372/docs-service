package lrucache

import (
	"fmt"
	"sync"
)

type node[K comparable] struct {
	prev, next *node[K]
	key        K
	value      any
}

type LRUCache[K comparable] struct {
	head, tail *node[K]
	mp         map[K]*node[K]
	capacity   int
	generation uint64
	mu         sync.Mutex
}

func NewLRUCache[K comparable](capacity int) (*LRUCache[K], error) {
	if capacity <= 0 {
		return nil, fmt.Errorf("invalid capacity: %d", capacity)
	}

	head := node[K]{}
	tail := node[K]{}

	head.next = &tail
	tail.prev = &head
	return &LRUCache[K]{
		head:     &head,
		tail:     &tail,
		mp:       make(map[K]*node[K]),
		capacity: capacity,
		mu:       sync.Mutex{},
	}, nil
}

// Return the value of the key if the key exists, otherwise return nil.
func (c *LRUCache[K]) Get(key K) any {
	v, _ := c.GetWithGeneration(key)
	return v
}

// GetWithGeneration lets a caller discard a slow load if the cache was invalidated meanwhile.
func (c *LRUCache[K]) GetWithGeneration(key K) (any, uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if n, ok := c.mp[key]; ok {
		c.remove(n)
		c.insert(n)

		return n.value, c.generation
	}

	return nil, c.generation
}

func (c *LRUCache[K]) Put(key K, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.put(key, value)
}

func (c *LRUCache[K]) PutIfCurrent(key K, value any, generation uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.generation == generation {
		c.put(key, value)
	}
}

func (c *LRUCache[K]) put(key K, value any) {
	if _, ok := c.mp[key]; ok {
		c.remove(c.mp[key])
	}

	if len(c.mp) == c.capacity {
		c.remove(c.tail.prev)
	}

	c.insert(&node[K]{
		key:   key,
		value: value,
	})
}

func (c *LRUCache[K]) Delete(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.generation++

	if n, ok := c.mp[key]; ok {
		c.remove(n)
	}
}

func (c *LRUCache[K]) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.generation++

	c.head.next = c.tail
	c.tail.prev = c.head
	c.mp = make(map[K]*node[K])
}

func (c *LRUCache[K]) remove(node *node[K]) {
	delete(c.mp, node.key)
	node.prev.next = node.next
	node.next.prev = node.prev
}

func (c *LRUCache[K]) insert(node *node[K]) {
	c.mp[node.key] = node
	next := c.head.next
	c.head.next = node
	node.prev = c.head
	next.prev = node
	node.next = next
}
