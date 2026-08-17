package redact

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
)

var (
	ErrEmpty     = errors.New("redact: empty name or needle")
	ErrDuplicate = errors.New("redact: duplicate name")
)

type rule struct {
	name   string
	needle string
}

type Mask struct {
	mu     sync.Mutex
	rules  []rule
	byName map[string]int
}

func New() *Mask {
	return &Mask{
		rules:  make([]rule, 0),
		byName: make(map[string]int),
	}
}

func (m *Mask) Add(name, needle string) error {
	if name == "" || needle == "" {
		return ErrEmpty
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.byName[name]; ok {
		return ErrDuplicate
	}
	m.byName[name] = len(m.rules)
	m.rules = append(m.rules, rule{name: name, needle: needle})
	return nil
}

func (m *Mask) Apply(text string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.rules {
		text = strings.ReplaceAll(text, r.needle, "["+r.name+"]")
	}
	return text
}

func (m *Mask) Names() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, 0, len(m.rules))
	for _, r := range m.rules {
		out = append(out, r.name)
	}
	sort.Strings(out)
	return out
}

func (m *Mask) Remove(name string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx, ok := m.byName[name]
	if !ok {
		return
	}
	m.rules = append(m.rules[:idx:idx], m.rules[idx+1:]...)
	delete(m.byName, name)
	for i := idx; i < len(m.rules); i++ {
		m.byName[m.rules[i].name] = i
	}
}

func (m *Mask) ApplyContext(ctx context.Context, text string) (string, error) {
	if err := ctx.Err(); err != nil {
		return text, err
	}
	return m.Apply(text), nil
}
