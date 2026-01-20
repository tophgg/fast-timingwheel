package fastwheel

// This file contains extension APIs for Wheel, such as helper functions for adding function-based jobs and scheduling periodic tasks.
// 此文件包含 Wheel 的扩展 API，例如用于添加基于函数的任务和调度周期性任务的辅助函数。

import (
	"time"
)

type FuncJob func()

func (f FuncJob) Run() {
	f()
}

func (w *Wheel) AddJobFunc(delay time.Duration, f func()) *Timer {
	return w.AddJob(delay, FuncJob(f))
}

func (w *Wheel) ScheduleFunc(interval time.Duration, f func()) *Timer {
	return w.Schedule(interval, FuncJob(f))
}

type periodicJob struct {
	w        *Wheel
	interval time.Duration
	job      Job
}

func (p *periodicJob) Run() {
	p.job.Run()
	p.w.AddJob(p.interval, p)
}

func (w *Wheel) Schedule(interval time.Duration, job Job) *Timer {
	// Schedule job periodically if interval > 0
	// 如果 interval > 0，则周期性调度任务
	if interval > 0 {
		pJob := &periodicJob{
			w:        w,
			interval: interval,
			job:      job,
		}
		return w.AddJob(interval, pJob)
	}
	return w.AddJob(interval, job)
}
