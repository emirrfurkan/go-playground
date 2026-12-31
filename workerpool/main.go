// Channel ile worker pool: 3 worker, 20 iş.
package main

import (
	"fmt"
	"sync"
	"time"
)

type Job struct{ ID, N int }

type Result struct {
	JobID    int
	WorkerID int
	Value    int
}

// Pool, jobs kanalındaki işleri `workers` adet goroutine ile işler.
// Tüm işler bitince results kanalı kapanır.
func Pool(workers int, jobs <-chan Job, fn func(int) int) <-chan Result {
	results := make(chan Result)
	var wg sync.WaitGroup
	for w := 1; w <= workers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := range jobs { // jobs kapanınca döngü biter
				results <- Result{JobID: j.ID, WorkerID: id, Value: fn(j.N)}
			}
		}(w)
	}
	go func() {
		wg.Wait()
		close(results)
	}()
	return results
}

func square(n int) int {
	time.Sleep(50 * time.Millisecond) // pahalı iş simülasyonu
	return n * n
}

func main() {
	const numJobs, numWorkers = 20, 3
	jobs := make(chan Job, numJobs)
	for i := 1; i <= numJobs; i++ {
		jobs <- Job{ID: i, N: i}
	}
	close(jobs)

	start := time.Now()
	perWorker := map[int]int{}
	sum := 0
	for r := range Pool(numWorkers, jobs, square) {
		fmt.Printf("worker %d → iş #%02d = %d\n", r.WorkerID, r.JobID, r.Value)
		perWorker[r.WorkerID]++
		sum += r.Value
	}
	fmt.Printf("toplam=%d, dağılım=%v, süre=%v\n", sum, perWorker, time.Since(start).Round(time.Millisecond))
}
