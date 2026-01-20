package fastwheel

// Level represents a single level in the hierarchical timing wheel. It contains a set of buckets and manages the time progression for that level.
// Level 表示分层时间轮中的一个层级。它包含一组 bucket 并管理该层级的时间推进。

type Level struct {
	tick        int64
	wheelSize   int
	interval    int64
	currentTime int64

	buckets []*bucket
}

func newLevel(tickMs int64, wheelSize int, startMs int64) *Level {
	l := &Level{
		tick:        tickMs,
		wheelSize:   wheelSize,
		interval:    tickMs * int64(wheelSize),
		currentTime: startMs - (startMs % tickMs),
		buckets:     make([]*bucket, wheelSize),
	}

	for i := range l.buckets {
		l.buckets[i] = newBucket()
	}

	return l
}

func (l *Level) addTimer(t *Timer, nowMs int64) bool {
	expiration := t.expiration

	if expiration < l.currentTime+l.tick {
		return false
	}

	if expiration >= l.currentTime+l.interval {
		return false
	}

	virtualId := expiration / l.tick
	index := virtualId % int64(l.wheelSize)
	l.buckets[index].add(t)

	return true
}

func (l *Level) advanceClock(nowMs int64) []*Timer {
	var expired []*Timer

	for l.currentTime+l.tick <= nowMs {
		l.currentTime += l.tick

		virtualId := l.currentTime / l.tick
		index := virtualId % int64(l.wheelSize)
		bucket := l.buckets[index]

		tasks := bucket.flush()
		expired = append(expired, tasks...)
	}

	return expired
}
