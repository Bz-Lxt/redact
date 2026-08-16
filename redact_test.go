package redact

import (
	"errors"
	"sync"
	"testing"
)

func TestApplyReplacesNeedle(t *testing.T) {
	m := New()
	if err := m.Add("token", "s3cret"); err != nil {
		t.Fatal(err)
	}
	got := m.Apply("x s3cret y")
	if got != "x [token] y" {
		t.Fatalf("got %q", got)
	}
}

func TestDuplicateKeepsFirst(t *testing.T) {
	m := New()
	if err := m.Add("token", "s3cret"); err != nil {
		t.Fatal(err)
	}
	err := m.Add("token", "other")
	if !errors.Is(err, ErrDuplicate) {
		t.Fatalf("want ErrDuplicate, got %v", err)
	}
	got := m.Apply("s3cret other")
	if got != "[token] other" {
		t.Fatalf("first rule should remain, got %q", got)
	}
}

func TestEmpty(t *testing.T) {
	m := New()
	if err := m.Add("", "x"); !errors.Is(err, ErrEmpty) {
		t.Fatalf("want ErrEmpty, got %v", err)
	}
	if err := m.Add("n", ""); !errors.Is(err, ErrEmpty) {
		t.Fatalf("want ErrEmpty, got %v", err)
	}
}

func TestApplyOrder(t *testing.T) {
	m := New()
	if err := m.Add("a", "ab"); err != nil {
		t.Fatal(err)
	}
	if err := m.Add("b", "c"); err != nil {
		t.Fatal(err)
	}
	got := m.Apply("ab c")
	if got != "[a] [b]" {
		t.Fatalf("got %q", got)
	}
}

func TestNamesCopyAndOrder(t *testing.T) {
	m := New()
	if err := m.Add("b", "1"); err != nil {
		t.Fatal(err)
	}
	if err := m.Add("a", "2"); err != nil {
		t.Fatal(err)
	}
	got := m.Names()
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("want [a b], got %v", got)
	}
	got[0] = "z"
	again := m.Names()
	if len(again) != 2 || again[0] != "a" || again[1] != "b" {
		t.Fatalf("copy mutated internal, got %v", again)
	}
}

func TestRemoveSilent(t *testing.T) {
	m := New()
	m.Remove("gone")
	if err := m.Add("token", "s3cret"); err != nil {
		t.Fatal(err)
	}
	m.Remove("token")
	if names := m.Names(); len(names) != 0 {
		t.Fatalf("want empty names, got %v", names)
	}
	if got := m.Apply("s3cret"); got != "s3cret" {
		t.Fatalf("removed rule still applied, got %q", got)
	}
}

func TestConcurrentAdd(t *testing.T) {
	m := New()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			name := string(rune('a' + n))
			_ = m.Add(name, name)
		}(i)
	}
	wg.Wait()
	if len(m.Names()) != 20 {
		t.Fatalf("want 20 names, got %v", m.Names())
	}
}
