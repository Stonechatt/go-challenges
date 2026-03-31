package cache

import "testing"

func TestDLL_InsertAndRemove(t *testing.T) {
	l := NewDoubleLinkedList[int]()

	t.Run("Insert at head and tail", func(t *testing.T) {
		l.InsertAtHead(10)
		l.InsertAtHead(20)
		l.InsertAtTail(30)

		// current state: [20, 10, 30]
		if l.Head().data != 20 {
			t.Errorf("Expected head 20, got %v", l.Head().data)
		}
		if l.Tail().data != 30 {
			t.Errorf("Expected tail 30, got %v", l.Tail().data)
		}
	})

	t.Run("Remove head", func(t *testing.T) {
		// current state: [20, 10, 30]
		removed := l.RemoveHead()
		if removed == nil || removed.data != 20 {
			t.Errorf("Expected to remove 20, got %v", removed)
		}
		if l.Head().data != 10 {
			t.Errorf("New head should be 10, got %v", l.Tail().data)
		}
	})

	t.Run("Remove tail", func(t *testing.T) {
		// current state: [10, 30]
		removed := l.RemoveTail()
		if removed == nil || removed.data != 30 {
			t.Errorf("Expected to remove 30, got %v", removed)
		}
		if l.Tail().data != 10 {
			t.Errorf("New tail should be 10, got %v", l.Tail().data)
		}
	})
}

func TestDLL_MoveToHead(t *testing.T) {
	l := NewDoubleLinkedList[int]()
	l.InsertAtHead(10)
	l.InsertAtHead(20)
	l.InsertAtTail(30)

	// current state: [20, 10, 30]
	t.Run("Move tail to head", func(t *testing.T) {
		tailNode := l.Tail()
		l.MoveToHead(tailNode)

		if l.Head().data != 30 {
			t.Errorf("Expected head to be 20, got %v", l.Head().data)
		}
		if l.Tail().data != 10 {
			t.Errorf("Expected tail to be 10, got %v", l.Tail().data)
		}
	})

	t.Run("Move existing head to head", func(t *testing.T) {
		// current state: [30, 20, 10]
		l.MoveToHead(l.Head())
		if l.Head().data != 30 {
			t.Error("Moving head to head should change nothing")
		}
	})
}

func TestDLL_EdgeCases(t *testing.T) {
	l := NewDoubleLinkedList[int]()

	t.Run("Empty list removal", func(t *testing.T) {
		if res := l.RemoveHead(); res != nil {
			t.Error("Removing from empty list should return nil")
		}
	})

	t.Run("Removal of the single node in list", func(t *testing.T) {
		l.InsertAtHead(10)
		removed := l.RemoveTail()

		if removed == nil {
			t.Fatal("Expected 10, but got nil")
		}
		if removed.data != 10 {
			t.Errorf("Expected 10, but got %v", removed.data)
		}
		if l.Head() != nil || l.Tail() != nil {
			t.Error("List should be empty")
		}
	})
}
