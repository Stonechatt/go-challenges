package cache

import "fmt"

type Cache[T any] interface {
	Capacity() int
	Len() int
	Get(k string) (T, bool)
	Put(k string, v T)
	Show()
}

// ---------------------------------------- O(n) eviction ----------------------------------------

type lruCacheSlowEviction[T any] struct {
	capacity int
	// map for easy element access
	keyMap map[string]*Node[T]
	// list for preserving order of use
	list DoubleLinkedList[T]
}

func NewLRUCacheSlowEviction[T any](capacity int) Cache[T] {
	return &lruCacheSlowEviction[T]{
		capacity: capacity,
		keyMap:   make(map[string]*Node[T], capacity),
		list:     NewDoubleLinkedList[T](),
	}
}

func (c *lruCacheSlowEviction[T]) Capacity() int {
	return c.capacity
}

func (c *lruCacheSlowEviction[T]) Len() int {
	return len(c.keyMap)
}

func (c *lruCacheSlowEviction[T]) Get(k string) (T, bool) {
	if node, ok := c.keyMap[k]; ok {
		c.list.MoveToHead(node)
		return node.data, true
	}
	var zero T
	return zero, false
}

func (c *lruCacheSlowEviction[T]) Put(k string, v T) {
	// check if the key already exists
	if existingNode, ok := c.keyMap[k]; ok {
		existingNode.data = v
		c.list.MoveToHead(existingNode)
		return
	}

	if len(c.keyMap) >= c.capacity {
		// remove the least used element from map - O(n)
		nodeToEvict := c.list.Tail() // not ideal in concurrent env - Observation 2
		for key, val := range c.keyMap {
			if val == nodeToEvict {
				delete(c.keyMap, key)
				break
			}
		}
		// remove the least used element from list
		c.list.RemoveTail()
	}

	// insert new node at tail using insert function's response - Observation 1
	node := c.list.InsertAtHead(v)
	c.keyMap[k] = node
}

func (c *lruCacheSlowEviction[T]) Show() {
	fmt.Printf("\nCache status:\t\t%d/%d items used\n", len(c.keyMap), c.capacity)

	// show keyMap
	fmt.Print("Map lookup table:\t")
	for k := range c.keyMap {
		fmt.Printf("[%s] ", k)
	}
	fmt.Println()

	// show list
	fmt.Print("MRU -> LRU list:\t")
	c.list.Show()
}

func RunLRUSlowEvictionDemo() {
	c := NewLRUCacheSlowEviction[int](5)

	fmt.Println("\n[Action] Put: 1, 2, 3")
	c.Put("1", 1)
	c.Put("2", 2)
	c.Put("3", 3)
	c.Show()

	fmt.Println("\n[Action] Put: 4, 5")
	c.Put("4", 4)
	c.Put("5", 5)
	c.Show()

	fmt.Println("\n[Action] Put: 6")
	c.Put("6", 6)
	c.Show()

	fmt.Println("\n[Action] Put: 7")
	c.Put("7", 7)
	c.Show()

	fmt.Println("\n[Action] Get: 5")
	c.Get("5")
	c.Show()

	fmt.Println("\n[Action] Put: 8")
	c.Put("8", 8)
	c.Show()

	fmt.Println("\n[Action] Get: 4")
	c.Get("4")
	c.Show()

	fmt.Println("\n[Action] Put: 9")
	c.Put("9", 9)
	c.Show()
	fmt.Println()
}

// ---------------------------------------- O(1) eviction ----------------------------------------

type lruCache[T any] struct {
	capacity int
	// map for easy element access
	keyMap map[string]*Node[cacheEntry[T]]
	// list for preserving order of use
	list DoubleLinkedList[cacheEntry[T]]
}

type cacheEntry[T any] struct {
	k string
	v T
}

func NewLRUCacheFastEviction[T any](capacity int) Cache[T] {
	return &lruCache[T]{
		capacity: capacity,
		keyMap:   make(map[string]*Node[cacheEntry[T]], capacity),
		list:     NewDoubleLinkedList[cacheEntry[T]](),
	}
}

func (c *lruCache[T]) Capacity() int {
	return c.capacity
}

func (c *lruCache[T]) Len() int {
	return len(c.keyMap)
}

func (c *lruCache[T]) Get(k string) (T, bool) {
	if node, ok := c.keyMap[k]; ok {
		c.list.MoveToHead(node)
		return node.data.v, true
	}
	var zero T
	return zero, false
}

func (c *lruCache[T]) Put(k string, v T) {
	// check if the key already exists
	if existingNode, ok := c.keyMap[k]; ok {
		existingNode.data.v = v
		c.list.MoveToHead(existingNode)
		return
	}

	if len(c.keyMap) >= c.capacity {
		// remove the least used element from list
		removed := c.list.RemoveTail() // use delete function's response to later remove from map - Observation 2
		// remove the least used element from map - O(1)
		delete(c.keyMap, removed.data.k)
	}

	// insert new node at tail using insert function's response - Observation 1
	node := c.list.InsertAtHead(cacheEntry[T]{k: k, v: v})
	c.keyMap[k] = node
}

func (c *lruCache[T]) Show() {
	fmt.Printf("\nCache status:\t\t%d/%d items used\n", len(c.keyMap), c.capacity)

	// show keyMap
	fmt.Print("Map lookup table:\t")
	for k := range c.keyMap {
		fmt.Printf("[%s] ", k)
	}
	fmt.Println()

	// show list
	fmt.Print("MRU -> LRU list:\t")
	c.list.Show()
}

func RunLRUDemo() {
	c := NewLRUCacheFastEviction[string](3)

	fmt.Println("\n[Action] Put: A, B")
	c.Put("A", "Alfa")
	c.Put("B", "Bravo")
	c.Show()

	fmt.Println("\n[Action] Put: C")
	c.Put("C", "Charlie")
	c.Show()

	fmt.Println("\n[Action] Put: D")
	c.Put("D", "Delta")
	c.Show()

	fmt.Println("\n[Action] Get: B")
	c.Get("B")
	c.Show()

	fmt.Println("\n[Action] Put: E")
	c.Put("E", "Echo")
	c.Show()

	fmt.Println("\n[Action] Put: F")
	c.Put("F", "Foxtrot")
	c.Show()
	fmt.Println()
}
