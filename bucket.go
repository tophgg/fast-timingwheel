package fastwheel

// bucket represents a slot in the timing wheel.
// It uses a doubly linked list to store timers.
// bucket 表示时间轮中的一个槽。它使用双向链表来存储定时器。

import (
	"unsafe"
)

// bucket is a simple doubly linked list.
// Not thread-safe.
type bucket struct {
	head *Timer
	tail *Timer
}

func newBucket() *bucket {
	return &bucket{}
}

func (b *bucket) add(t *Timer) {
	t.bucket = unsafe.Pointer(b)

	if b.tail == nil {
		b.head = t
		b.tail = t
		t.next = nil
		t.prev = nil
	} else {
		b.tail.next = t
		t.prev = b.tail
		t.next = nil
		b.tail = t
	}
}

func (b *bucket) remove(t *Timer) bool {
	if t.bucket != unsafe.Pointer(b) {
		return false
	}

	if t.prev != nil {
		t.prev.next = t.next
	} else {
		b.head = t.next
	}

	if t.next != nil {
		t.next.prev = t.prev
	} else {
		b.tail = t.prev
	}

	t.next = nil
	t.prev = nil
	t.bucket = nil
	return true
}

func (b *bucket) flush() []*Timer {
	var timers []*Timer
	current := b.head

	b.head = nil
	b.tail = nil

	for current != nil {
		next := current.next
		current.next = nil
		current.prev = nil
		current.bucket = nil

		timers = append(timers, current)
		current = next
	}

	return timers
}
