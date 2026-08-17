package redact_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/Bz-Lxt/redact"
)

func TestNeedleListingsStayIndependent(t *testing.T) {
	m := redact.New()
	const n = 200
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			name := fmt.Sprintf("n%d", i)
			needle := fmt.Sprintf("k%d", i)
			if err := m.Add(name, needle); err != nil {
				t.Error(err)
			}
		}(i)
	}
	close(start)
	wg.Wait()
	if got := len(m.Names()); got != n {
		t.Fatalf("Names=%d want %d", got, n)
	}
	first := m.Needles()
	second := m.Needles()
	if len(first) < 1 || len(second) < 1 {
		t.Fatalf("empty listings first=%d second=%d", len(first), len(second))
	}
	first[0] = "mutated"
	if second[0] == "mutated" {
		t.Fatalf("caller edit leaked into the other listing: %v", second)
	}
}
