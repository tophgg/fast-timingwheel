package fastwheel

// ShardedWheel is a wrapper around multiple Wheels to reduce lock contention. It uses sharding to distribute timers across multiple internal wheels.
// ShardedWheel 是多个 Wheel 的包装器，旨在减少锁争用。它使用分片技术将定时器分布在多个内部时间轮上。

import (
	"hash/crc32"
	"time"
)

type ShardedWheel struct {
	shards []*Wheel
	mask   uint32
}

func NewSharded(shardCount int, tick time.Duration, wheelSize, levelCount int) *ShardedWheel {
	if shardCount <= 0 {
		shardCount = 8
	}

	shards := make([]*Wheel, shardCount)
	for i := 0; i < shardCount; i++ {
		shards[i] = New(tick, wheelSize, levelCount)
	}

	return &ShardedWheel{
		shards: shards,
		mask:   uint32(shardCount),
	}
}

func (sw *ShardedWheel) Start() {
	for _, w := range sw.shards {
		w.Start()
	}
}

func (sw *ShardedWheel) Stop() {
	for _, w := range sw.shards {
		w.Stop()
	}
}

func (sw *ShardedWheel) AddJobByString(key string, delay time.Duration, job Job) *Timer {
	hash := crc32.ChecksumIEEE([]byte(key))
	idx := hash % sw.mask
	return sw.shards[idx].AddJob(delay, job)
}

func (sw *ShardedWheel) AddJobByInt(id int64, delay time.Duration, job Job) *Timer {
	idx := uint64(id) % uint64(sw.mask)
	return sw.shards[idx].AddJob(delay, job)
}

func (sw *ShardedWheel) AddJobRandom(delay time.Duration, job Job) *Timer {
	// Simple round-robin or random selection could be used here.
	// For simplicity, we can use current time as source of randomness or just pick 0 if not strict.
	// But let's just expose basic sharding.
	// If user wants random, they can pick a shard manually?
	// Or we provide a helper. Let's provide a helper that uses time.
	idx := time.Now().UnixNano() % int64(len(sw.shards))
	return sw.shards[idx].AddJob(delay, job)
}
