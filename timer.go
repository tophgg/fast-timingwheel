package fastwheel

// Timer represents a scheduled task. It contains the expiration time, the task to execute, and pointers for the linked list.
// Timer 表示一个被调度的任务。它包含过期时间、要执行的任务以及用于链表的指针。

import (
	"unsafe"
)

type Job interface {
	Run()
}

type Timer struct {
	expiration int64
	task       Job

	w *Wheel

	next *Timer
	prev *Timer

	bucket unsafe.Pointer // *bucket
}

func (t *Timer) GetExpiration() int64 {
	return t.expiration
}

func (t *Timer) Stop() {
	if t.w != nil {
		t.w.RemoveJob(t)
	}
}
