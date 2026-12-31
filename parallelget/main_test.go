package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetchAllRunsInParallel(t *testing.T) {
	const delay = 200 * time.Millisecond
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(delay)
		if r.URL.Path == "/missing" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	urls := []string{srv.URL + "/a", srv.URL + "/b", srv.URL + "/missing", srv.URL + "/c", "http://127.0.0.1:0/bad"}
	start := time.Now()
	res := FetchAll(context.Background(), srv.Client(), urls)
	elapsed := time.Since(start)

	// Sıralı olsaydı ~4*delay sürerdi.
	if elapsed > 2*delay {
		t.Fatalf("paralel çalışmadı: %v", elapsed)
	}
	want := []int{200, 200, 404, 200}
	for i, w := range want {
		if res[i].Err != nil || res[i].Status != w {
			t.Errorf("%s: status=%d err=%v, beklenen %d", res[i].URL, res[i].Status, res[i].Err, w)
		}
	}
	if res[4].Err == nil {
		t.Error("geçersiz adres için hata bekleniyordu")
	}
}
