package main

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestPool(t *testing.T) {
	tests := []struct {
		name    string
		workers int
		jobs    int
	}{
		{"3 worker 20 iş", 3, 20},
		{"1 worker", 1, 5},
		{"işten fazla worker", 10, 3},
		{"iş yok", 3, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			jobs := make(chan Job, tc.jobs)
			wantSum := 0
			for i := 1; i <= tc.jobs; i++ {
				jobs <- Job{ID: i, N: i}
				wantSum += i * i
			}
			close(jobs)

			var active, maxActive int32
			fn := func(n int) int {
				cur := atomic.AddInt32(&active, 1)
				for {
					m := atomic.LoadInt32(&maxActive)
					if cur <= m || atomic.CompareAndSwapInt32(&maxActive, m, cur) {
						break
					}
				}
				time.Sleep(5 * time.Millisecond)
				atomic.AddInt32(&active, -1)
				return n * n
			}

			seen := map[int]bool{}
			sum := 0
			for r := range Pool(tc.workers, jobs, fn) {
				if seen[r.JobID] {
					t.Fatalf("iş #%d iki kez işlendi", r.JobID)
				}
				seen[r.JobID] = true
				sum += r.Value
			}
			if len(seen) != tc.jobs || sum != wantSum {
				t.Fatalf("işlenen=%d toplam=%d, beklenen %d/%d", len(seen), sum, tc.jobs, wantSum)
			}
			if int(maxActive) > tc.workers {
				t.Fatalf("eşzamanlılık %d > worker sayısı %d", maxActive, tc.workers)
			}
		})
	}
}
