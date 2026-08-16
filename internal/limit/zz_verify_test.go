package limit

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestVerifyBucketQuotaUnderConcurrency(t *testing.T) {
	const (
		senders = 200
		each    = 20
		quota   = senders * each
		rounds  = 12
	)

	for round := 1; round <= rounds; round++ {
		b := NewBucket("tenant-verify", quota)

		var allowed int64
		var wg sync.WaitGroup
		start := make(chan struct{})
		for i := 0; i < senders; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				for j := 0; j < each; j++ {
					if b.Allow(1) {
						atomic.AddInt64(&allowed, 1)
					}
				}
			}()
		}
		close(start)
		wg.Wait()

		extra := 0
		for b.Allow(1) {
			extra++
		}

		concurrent := atomic.LoadInt64(&allowed)
		total := int(concurrent) + extra
		if total != quota {
			t.Fatalf("第 %d 轮：配额上限 %d，实际总放行 %d 条（并发阶段 %d 条 + 之后补放 %d 条），超发 %d 条",
				round, quota, total, concurrent, extra, total-quota)
		}
		if used := b.Used(); used != quota {
			t.Fatalf("第 %d 轮：并发放行 %d 条后 Used() = %d，want %d，计数被并发丢失",
				round, concurrent, used, quota)
		}
	}
}
