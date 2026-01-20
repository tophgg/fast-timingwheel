package fastwheel

// This file contains extension APIs for ShardedWheel, providing helper methods for sharded task addition.
// 此文件包含 ShardedWheel 的扩展 API，提供了用于分片任务添加的辅助方法。

import (
	"time"
)

func (sw *ShardedWheel) AddJobFuncByString(key string, delay time.Duration, f func()) *Timer {
	return sw.AddJobByString(key, delay, FuncJob(f))
}

func (sw *ShardedWheel) AddJobFuncByInt(id int64, delay time.Duration, f func()) *Timer {
	return sw.AddJobByInt(id, delay, FuncJob(f))
}

func (sw *ShardedWheel) AddJobFuncRandom(delay time.Duration, f func()) *Timer {
	return sw.AddJobRandom(delay, FuncJob(f))
}
