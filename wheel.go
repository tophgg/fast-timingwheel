package fastwheel

// Wheel is a hierarchical timing wheel implementation.
// It manages a set of timers and executes them when they expire.
// Wheel 是分层时间轮的实现。它管理一组定时器并在到期时执行它们。

import (
	"sync"
	"time"
)

type Wheel struct {
	tick      time.Duration
	wheelSize int

	levels []*Level

	addC  chan *Timer
	stopC chan *Timer
	exitC chan struct{}

	ticker *time.Ticker
	wg     sync.WaitGroup
}

func New(tick time.Duration, wheelSize int, levelCount int) *Wheel {
	if tick <= 0 {
		tick = time.Millisecond
	}
	if wheelSize <= 0 {
		wheelSize = 20
	}
	if levelCount <= 0 {
		levelCount = 3
	}

	startMs := time.Now().UnixMilli()
	levels := make([]*Level, levelCount)

	currentTick := int64(tick / time.Millisecond)
	if currentTick <= 0 {
		currentTick = 1
	}

	for i := 0; i < levelCount; i++ {
		levels[i] = newLevel(currentTick, wheelSize, startMs)
		currentTick = currentTick * int64(wheelSize)
	}

	return &Wheel{
		tick:      tick,
		wheelSize: wheelSize,
		levels:    levels,
		addC:      make(chan *Timer, 1024),
		stopC:     make(chan *Timer, 1024),
		exitC:     make(chan struct{}),
	}
}

func (w *Wheel) Start() {
	w.ticker = time.NewTicker(w.tick)
	w.wg.Add(1)
	go w.run()
}

func (w *Wheel) Stop() {
	close(w.exitC)
	w.wg.Wait()
}

func (w *Wheel) AddJob(delay time.Duration, job Job) *Timer {
	if delay < 0 {
		delay = 0
	}

	t := &Timer{
		expiration: time.Now().Add(delay).UnixMilli(),
		task:       job,
		w:          w,
	}

	select {
	case w.addC <- t:
	case <-w.exitC:
	}

	return t
}

func (w *Wheel) RemoveJob(t *Timer) {
	select {
	case w.stopC <- t:
	case <-w.exitC:
	}
}

func (w *Wheel) run() {
	defer w.wg.Done()
	defer w.ticker.Stop()

	var pendingTimers []*Timer

	for {
		select {
		case <-w.exitC:
			return

		case t := <-w.addC:
			w.scheduleTimer(t)

		case t := <-w.stopC:
			w.cancelTimer(t)

		case <-w.ticker.C:
			nowMs := time.Now().UnixMilli()

			pendingTimers = pendingTimers[:0]

			for _, level := range w.levels {
				expired := level.advanceClock(nowMs)
				if len(expired) > 0 {
					pendingTimers = append(pendingTimers, expired...)
				}
			}

			for _, t := range pendingTimers {
				if t.expiration <= nowMs {
					go t.task.Run()
				} else {
					w.scheduleTimer(t)
				}
			}
		}
	}
}

func (w *Wheel) scheduleTimer(t *Timer) {
	nowMs := time.Now().UnixMilli()

	if t.expiration <= nowMs {
		go t.task.Run()
		return
	}

	// If the timer expires within the current tick of the first level, run it immediately.
	// This prevents it from falling through to higher levels (which have larger ticks) and being delayed.
	if t.expiration < w.levels[0].currentTime+w.levels[0].tick {
		go t.task.Run()
		return
	}

	for _, level := range w.levels {
		// match level
		if level.addTimer(t, nowMs) {
			return
		}
	}

	// not find match level save in lastLevel
	lastLevel := w.levels[len(w.levels)-1]
	virtualId := t.expiration / lastLevel.tick
	index := virtualId % int64(lastLevel.wheelSize)
	lastLevel.buckets[index].add(t)
}

func (w *Wheel) cancelTimer(t *Timer) {
	if t.bucket == nil {
		return
	}
	b := (*bucket)(t.bucket)
	b.remove(t)
}
