package fastwheel_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	fastwheel "github.com/tophgg/fast-timingwheel"
)

// TestWheel_AddJobFunc tests the basic AddJobFunc functionality.
// 测试 AddJobFunc 的基本功能。
func TestWheel_AddJobFunc(t *testing.T) {
	tw := fastwheel.New(time.Millisecond, 20, 3)
	tw.Start()
	defer tw.Stop()

	done := make(chan struct{})
	start := time.Now()
	delay := 50 * time.Millisecond

	tw.AddJobFunc(delay, func() {
		close(done)
	})

	select {
	case <-done:
		elapsed := time.Since(start)
		// Allow small deviation for high load or scheduler latency
		if elapsed < delay-5*time.Millisecond {
			t.Errorf("Job executed too early: %v < %v", elapsed, delay)
		}
		// Allow some tolerance for execution time
		if elapsed > delay+20*time.Millisecond {
			t.Logf("Job executed with some delay: %v > %v", elapsed, delay)
		}
	case <-time.After(delay + 100*time.Millisecond):
		t.Errorf("Job did not execute within expected time")
	}
}

// TestWheel_ScheduleFunc tests the periodic scheduling.
// 测试周期性调度功能。
func TestWheel_ScheduleFunc(t *testing.T) {
	tw := fastwheel.New(time.Millisecond, 20, 3)
	tw.Start()
	defer tw.Stop()

	const count = 3
	var executedCount int32
	done := make(chan struct{})

	interval := 20 * time.Millisecond
	timer := tw.ScheduleFunc(interval, func() {
		if atomic.AddInt32(&executedCount, 1) == count {
			close(done)
		}
	})
	defer timer.Stop()

	select {
	case <-done:
		// Success
	case <-time.After(interval*time.Duration(count) + 100*time.Millisecond):
		t.Errorf("Scheduled job did not execute %d times within expected time", count)
	}
}

// TestWheel_StopTimer tests stopping a timer.
// 测试停止定时器。
func TestWheel_StopTimer(t *testing.T) {
	tw := fastwheel.New(time.Millisecond, 20, 3)
	tw.Start()
	defer tw.Stop()

	executed := int32(0)
	delay := 50 * time.Millisecond
	timer := tw.AddJobFunc(delay, func() {
		atomic.StoreInt32(&executed, 1)
	})

	// Ensure the timer is added before stopping it
	time.Sleep(10 * time.Millisecond)

	timer.Stop()

	time.Sleep(delay + 20*time.Millisecond)

	if atomic.LoadInt32(&executed) == 1 {
		t.Errorf("Timer executed despite being stopped")
	}
}

// TestShardedWheel tests the sharded timing wheel.
// 测试分片时间轮。
func TestShardedWheel(t *testing.T) {
	stw := fastwheel.NewSharded(4, time.Millisecond, 20, 3)
	stw.Start()
	defer stw.Stop()

	var wg sync.WaitGroup
	count := 10
	wg.Add(count)

	for i := 0; i < count; i++ {
		stw.AddJobFuncByInt(int64(i), 10*time.Millisecond, func() {
			wg.Done()
		})
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Success
	case <-time.After(100 * time.Millisecond):
		t.Errorf("Sharded jobs did not complete in time")
	}
}

// BenchmarkWheel_Add benchmarks adding jobs to Wheel.
// 基准测试：向 Wheel 添加任务。
func BenchmarkWheel_Add(b *testing.B) {
	tw := fastwheel.New(time.Millisecond, 20, 3)
	tw.Start()
	defer tw.Stop()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tw.AddJobFunc(time.Second, func() {})
	}
}

// BenchmarkShardedWheel_Add benchmarks adding jobs to ShardedWheel.
// 基准测试：向 ShardedWheel 添加任务。
func BenchmarkShardedWheel_Add(b *testing.B) {
	stw := fastwheel.NewSharded(8, time.Millisecond, 20, 3)
	stw.Start()
	defer stw.Stop()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			stw.AddJobFuncByInt(int64(i), time.Second, func() {})
			i++
		}
	})
}
