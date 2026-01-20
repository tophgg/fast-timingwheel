package fastwheel_test

import (
	"fmt"
	"sync"
	"testing"
	"time"

	fastwheel "github.com/tophgg/fast-timingwheel"
)

// BenchmarkNativeTimers benchmarks the standard library's time.AfterFunc.
// It measures the time to schedule and execute N timers.
func BenchmarkNativeTimers(b *testing.B) {
	benchmarks := []struct {
		name  string
		count int
		delay time.Duration
	}{
		{"1K_timers_100ms", 1000, 100 * time.Millisecond},
		{"10K_timers_100ms", 10000, 100 * time.Millisecond},
		{"100K_timers_1s", 100000, 1 * time.Second},
	}

	for _, bm := range benchmarks {
		b.Run(bm.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				var wg sync.WaitGroup
				wg.Add(bm.count)
				for j := 0; j < bm.count; j++ {
					time.AfterFunc(bm.delay, func() {
						wg.Done()
					})
				}
				wg.Wait()
			}
		})
	}
}

// BenchmarkTimingWheelAfterTimeout benchmarks the TimingWheel's AddJobFunc.
// It measures the time to schedule and execute N timers.
func BenchmarkTimingWheelAfterTimeout(b *testing.B) {
	benchmarks := []struct {
		name  string
		count int
		delay time.Duration
	}{
		{"1K_timers_100ms", 1000, 100 * time.Millisecond},
		{"10K_timers_100ms", 10000, 100 * time.Millisecond},
		{"100K_timers_1s", 100000, 1 * time.Second},
	}

	for _, bm := range benchmarks {
		b.Run(bm.name, func(b *testing.B) {
			// Create a new wheel for each run to ensure clean state or reuse?
			// Reuse is better for stability, but we need to make sure we don't overflow buffer.
			// 100k timers might overflow default buffer if we don't consume fast enough.
			// But here we wait for them to finish.
			tw := fastwheel.New(10*time.Millisecond, 20, 3)
			tw.Start()
			defer tw.Stop()

			b.ResetTimer()
			fmt.Printf("Starting benchmark %s with N=%d\n", bm.name, b.N)
			for i := 0; i < b.N; i++ {
				var wg sync.WaitGroup
				wg.Add(bm.count)
				for j := 0; j < bm.count; j++ {
					tw.AddJobFunc(bm.delay, func() {
						wg.Done()
					})
				}
				wg.Wait()
				if i%10 == 0 {
					fmt.Printf(".")
				}
			}
			fmt.Println()
		})
	}
}

// BenchmarkMemoryComparison compares memory usage for adding timers (without waiting).
func BenchmarkMemoryComparison(b *testing.B) {
	b.Run("Native_10K_timers", func(b *testing.B) {
		count := 10000
		for i := 0; i < b.N; i++ {
			for j := 0; j < count; j++ {
				time.AfterFunc(time.Hour, func() {})
			}
		}
	})

	b.Run("TimingWheel_10K_timers", func(b *testing.B) {
		count := 10000
		tw := fastwheel.New(10*time.Millisecond, 20, 3)
		tw.Start()
		defer tw.Stop()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			for j := 0; j < count; j++ {
				tw.AddJobFunc(time.Hour, func() {})
			}
		}
	})
}

// BenchmarkTimingWheel_Memory tests memory usage for large number of timers.
func BenchmarkTimingWheel_Memory(b *testing.B) {
	counts := []int{100000, 1000000} // 10M might be too slow for CI/interactive
	for _, count := range counts {
		b.Run(fmt.Sprintf("Timers_%d", count), func(b *testing.B) {
			tw := fastwheel.New(10*time.Millisecond, 20, 3)
			tw.Start()
			defer tw.Stop()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				for j := 0; j < count; j++ {
					tw.AddJobFunc(time.Hour, func() {})
				}
			}
		})
	}
}

// BenchmarkNativeTimer_Memory tests memory usage for large number of native timers.
func BenchmarkNativeTimer_Memory(b *testing.B) {
	counts := []int{100000, 1000000}
	for _, count := range counts {
		b.Run(fmt.Sprintf("Timers_%d", count), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				for j := 0; j < count; j++ {
					time.AfterFunc(time.Hour, func() {})
				}
			}
		})
	}
}
