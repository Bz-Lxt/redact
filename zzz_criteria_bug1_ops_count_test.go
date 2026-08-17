package redact_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/Bz-Lxt/redact"
)

func TestOpsMatchesSuccessfulAdds(t *testing.T) {
	m := redact.New()
	const n = 200
	start := make(chan struct{})
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			name := fmt.Sprintf("n%d", i)
			if err := m.Add(name, name); err != nil {
				errs <- err
			}
		}(i)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("Add: %v", err)
	}
	if got := len(m.Names()); got != n {
		t.Fatalf("Names=%d want %d", got, n)
	}
	if m.Ops() != n {
		t.Fatalf("Ops=%d want %d", m.Ops(), n)
	}
}
