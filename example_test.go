package fastwheel_test

import (
	"fmt"
	"time"

	fastwheel "github.com/tophgg/fast-timingwheel"
)

func ExampleNew() {
	tw := fastwheel.New(10*time.Millisecond, 20, 3)
	tw.Start()
	defer tw.Stop()

	c := make(chan string)
	tw.AddJobFunc(50*time.Millisecond, func() {
		c <- "Hello World"
	})

	fmt.Println(<-c)

	timer := tw.ScheduleFunc(100*time.Millisecond, func() {
		fmt.Println("Tick")
	})

	time.Sleep(390 * time.Millisecond)

	timer.Stop()

	// Unordered output:
	// Hello World
	// Tick
	// Tick
	// Tick
}

func ExampleNewSharded() {
	stw := fastwheel.NewSharded(8, 10*time.Millisecond, 20, 3)
	stw.Start()
	defer stw.Stop()

	userIds := []int64{1001, 1002, 1003}

	for _, uid := range userIds {
		stw.AddJobFuncByInt(uid, 50*time.Millisecond, func() {
			// fmt.Printf("User %d timeout\n", uid)
		})
	}

	time.Sleep(100 * time.Millisecond)
}
