package cache

import (
	"fmt"
	"os"
	"strconv"
	"testing"
)

func BenchmarkCacheEviction(b *testing.B) {
	// save original stdout, point stdout to nothing and restore after benchmark completion
	// in order to dismiss prints
	oldStdout := os.Stdout
	os.Stdout, _ = os.Open(os.DevNull)
	defer func() { os.Stdout = oldStdout }()

	// testing different capacities
	capacities := []int{100, 1000, 5000, 10000}

	for _, cap := range capacities {
		// test LRU cache with slow eviction
		b.Run(fmt.Sprintf("Slow-Cap-%d", cap), func(b *testing.B) {
			c := NewLRUCacheSlowEviction[int](cap)
			for i := 0; i < b.N; i++ {
				c.Put(strconv.Itoa(i), i)
			}
		})

		// test O(1) LRU cache
		b.Run(fmt.Sprintf("Fast-Cap-%d", cap), func(b *testing.B) {
			c := NewLRUCacheFastEviction[int](cap)
			for i := 0; i < b.N; i++ {
				c.Put(strconv.Itoa(i), i)
			}
		})
	}
}

func TestLRUCacheFastEviction(t *testing.T) {
	c := NewLRUCacheFastEviction[string](2)

	t.Run("Basic Put and Get", func(t *testing.T) {
		c.Put("A", "Alfa")
		val, found := c.Get("A")
		if !found || val != "Alfa" {
			t.Errorf("Expected Alfa, got %v (found: %v)", val, found)
		}
	})

	t.Run("Update existing key", func(t *testing.T) {
		c.Put("A", "Apple")
		val, _ := c.Get("A")
		if val != "Apple" {
			t.Errorf("Expected updated value Apple, got %v", val)
		}
		if c.Len() != 1 {
			t.Errorf("Expected length 1, got %d", c.Len())
		}
	})

	t.Run("Eviction logic", func(t *testing.T) {
		// current state: [A]
		c.Put("B", "Bravo")
		c.Put("C", "Charlie")

		_, foundA := c.Get("A")
		if foundA {
			t.Error("Key A should have been evicted")
		}

		valB, foundB := c.Get("B")
		if !foundB || valB != "Bravo" {
			t.Error("Key B should still be in cache")
		}
	})

	t.Run("LRU promotion", func(t *testing.T) {
		// current state: [B, C]
		c.Get("C")
		c.Put("D", "Delta")

		_, foundB := c.Get("B")
		if foundB {
			t.Error("Key B should have been evicted after C was promoted")
		}

		if c.Len() != 2 {
			t.Errorf("Expected length 2, got %d", c.Len())
		}
	})
}
