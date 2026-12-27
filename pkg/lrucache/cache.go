package lrucache

import (
	"fmt"
	"sync"
)

type node struct {
	prev, next *node
	key        string
	value      any
}

type LRUCache struct {
	head, tail *node
	mp         map[string]*node
	capacity   int
	mu         sync.Mutex
}

func NewLRUCache(capacity int) (*LRUCache, error) {
	if capacity <= 0 {
		return nil, fmt.Errorf("invalid capacity: %d", capacity)
	}

	head := node{
		prev:  nil,
		next:  nil,
		key:   "",
		value: nil,
	}

	tail := node{
		prev:  nil,
		next:  nil,
		key:   "",
		value: nil,
	}

	head.next = &tail
	tail.prev = &head
	return &LRUCache{
		head:     &head,
		tail:     &tail,
		mp:       make(map[string]*node),
		capacity: capacity,
		mu:       sync.Mutex{},
	}, nil
}

// Return the value of the key if the key exists, otherwise return nil.
func (c *LRUCache) Get(key string) any {
	c.mu.Lock()
	defer c.mu.Unlock()

	if n, ok := c.mp[key]; ok {
		c.remove(n)
		c.insert(n)

		return n.value
	}

	return nil
}

func (c *LRUCache) Put(key string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, ok := c.mp[key]; ok {
		c.remove(c.mp[key])
	}

	if len(c.mp) == c.capacity {
		c.remove(c.tail.prev)
	}

	c.insert(&node{
		prev:  nil,
		next:  nil,
		key:   key,
		value: value,
	})
}

func (c *LRUCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if n, ok := c.mp[key]; ok {
		c.remove(n)
	}
}

func (c *LRUCache) remove(node *node) {
	delete(c.mp, node.key)
	node.prev.next = node.next
	node.next.prev = node.prev
}

func (c *LRUCache) insert(node *node) {
	c.mp[node.key] = node
	next := c.head.next
	c.head.next = node
	node.prev = c.head
	next.prev = node
	node.next = next
}
