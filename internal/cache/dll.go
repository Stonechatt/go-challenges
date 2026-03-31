package cache

import (
	"fmt"
)

type DoubleLinkedList[T any] interface {
	Head() *Node[T]
	Tail() *Node[T]
	InsertAtHead(data T) *Node[T]
	InsertAtTail(data T) *Node[T]
	RemoveHead() *Node[T]
	RemoveTail() *Node[T]
	MoveToHead(node *Node[T])
	Show()
}

type doubleLinkedList[T any] struct {
	head *Node[T]
	tail *Node[T]
}

type Node[T any] struct {
	data T
	next *Node[T]
	prev *Node[T]
}

// return as interface
func NewDoubleLinkedList[T any]() DoubleLinkedList[T] {
	return &doubleLinkedList[T]{
		head: nil,
		tail: nil,
	}
}

func (l *doubleLinkedList[T]) Head() *Node[T] {
	return l.head
}

func (l *doubleLinkedList[T]) Tail() *Node[T] {
	return l.tail
}

func (l *doubleLinkedList[T]) InsertAtHead(data T) *Node[T] {
	newNode := &Node[T]{
		data: data,
	}

	if l.head == nil {
		l.head = newNode
		l.tail = newNode
	} else {
		newNode.next = l.head
		l.head.prev = newNode
		l.head = newNode
	}

	return newNode
}

func (l *doubleLinkedList[T]) InsertAtTail(data T) *Node[T] {
	newNode := &Node[T]{
		data: data,
	}

	if l.head == nil {
		l.head = newNode
		l.tail = newNode
	} else {
		l.tail.next = newNode
		newNode.prev = l.tail
		l.tail = newNode
	}

	return newNode
}

func (l *doubleLinkedList[T]) RemoveHead() *Node[T] {
	if l.head == nil {
		return nil
	}

	if l.head == l.tail {
		l.head = nil
		l.tail = nil
		return nil
	}

	removed := l.head
	l.head = l.head.next
	l.head.prev = nil
	return removed
}

func (l *doubleLinkedList[T]) RemoveTail() *Node[T] {
	if l.tail == nil {
		return nil
	}

	removed := l.tail
	if l.tail == l.head {
		l.tail = nil
		l.head = nil
	} else {
		l.tail = l.tail.prev
		l.tail.next = nil
	}
	return removed
}

func (l *doubleLinkedList[T]) MoveToHead(node *Node[T]) {
	if node == nil || l.head == node {
		return
	} else if l.head == nil {
		return
	} else if l.head == l.tail {
		return
	} else if l.tail == node {
		node.prev.next = nil
		l.tail = node.prev
	} else {
		node.prev.next = node.next
		node.next.prev = node.prev
	}
	l.head.prev = node
	node.next = l.head
	node.prev = nil
	l.head = node
}

func (l *doubleLinkedList[T]) Show() {

	if l.head == nil {
		return
	}
	current := l.head

	for current != nil {
		fmt.Printf("%v ", current.data)
		current = current.next
	}

	fmt.Println()
}
