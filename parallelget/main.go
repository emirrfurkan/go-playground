// Goroutine + WaitGroup pratiği: birden fazla URL'ye paralel GET.
package main

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Result struct {
	URL      string
	Status   int
	Duration time.Duration
	Err      error
}

// FetchAll her URL için ayrı goroutine başlatır; sonuçlar giriş sırasıyla döner.
func FetchAll(ctx context.Context, client *http.Client, urls []string) []Result {
	results := make([]Result, len(urls))
	var wg sync.WaitGroup
	for i, u := range urls {
		wg.Add(1)
		go func(i int, u string) {
			defer wg.Done()
			start := time.Now()
			r := Result{URL: u}
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
			if err == nil {
				var resp *http.Response
				resp, err = client.Do(req)
				if err == nil {
					r.Status = resp.StatusCode
					resp.Body.Close()
				}
			}
			r.Err = err
			r.Duration = time.Since(start)
			results[i] = r // her goroutine kendi indeksine yazar: kilit gerekmez
		}(i, u)
	}
	wg.Wait()
	return results
}

func main() {
	urls := []string{
		"https://go.dev",
		"https://github.com",
		"https://pkg.go.dev",
		"https://www.google.com",
		"https://example.com",
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	start := time.Now()
	for _, r := range FetchAll(ctx, &http.Client{}, urls) {
		if r.Err != nil {
			fmt.Printf("%-25s HATA %v\n", r.URL, r.Err)
			continue
		}
		fmt.Printf("%-25s %d  %v\n", r.URL, r.Status, r.Duration.Round(time.Millisecond))
	}
	fmt.Println("toplam:", time.Since(start).Round(time.Millisecond))
}
