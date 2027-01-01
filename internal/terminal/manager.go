package terminal

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

const maxTerminals = 32

var (
	ErrNotFound = errors.New("no such terminal")
	ErrTooMany  = errors.New("too many terminals are open")
)

type Manager struct {
	mu        sync.Mutex
	terminals map[string]*Terminal
	starting  int
}

func NewManager() *Manager {
	return &Manager{terminals: map[string]*Terminal{}}
}

func (m *Manager) Start(spec Spec) (*Terminal, error) {
	return m.StartAfter(spec, func() error { return nil })
}

// StartAfter runs before once everything that can refuse the terminal has agreed, then starts it. An
// error of before is returned as it is and nothing is started.
func (m *Manager) StartAfter(spec Spec, before func() error) (*Terminal, error) {
	m.mu.Lock()
	full := len(m.terminals)+m.starting >= maxTerminals
	if !full {
		m.starting++
	}
	m.mu.Unlock()
	if full {
		return nil, ErrTooMany
	}
	t, err := prepareAndStart(spec, before)

	m.mu.Lock()
	defer m.mu.Unlock()
	m.starting--
	if err != nil {
		return nil, err
	}
	m.terminals[t.id] = t
	return t, nil
}

func prepareAndStart(spec Spec, before func() error) (*Terminal, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return nil, fmt.Errorf("make a terminal id: %w", err)
	}
	return start(hex.EncodeToString(raw), spec, before)
}

func (m *Manager) Get(id string) (*Terminal, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, found := m.terminals[id]
	if !found {
		return nil, ErrNotFound
	}
	return t, nil
}

func (m *Manager) Type(id string, input []byte) error {
	t, err := m.Get(id)
	if err != nil {
		return err
	}
	return t.Write(input)
}

func (m *Manager) Screen(id string) ([]string, error) {
	t, err := m.Get(id)
	if err != nil {
		return nil, err
	}
	return t.Screen(), nil
}

func (m *Manager) List() []Info {
	m.mu.Lock()
	infos := make([]Info, 0, len(m.terminals))
	for _, t := range m.terminals {
		infos = append(infos, t.Info())
	}
	m.mu.Unlock()
	sort.Slice(infos, func(i, j int) bool { return infos[i].StartedAt.Before(infos[j].StartedAt) })
	return infos
}

func (m *Manager) Close(id string) error {
	m.mu.Lock()
	t, found := m.terminals[id]
	delete(m.terminals, id)
	m.mu.Unlock()
	if !found {
		return ErrNotFound
	}
	t.Kill()
	return nil
}

func (m *Manager) CloseAll() {
	m.mu.Lock()
	terminals := m.terminals
	m.terminals = map[string]*Terminal{}
	m.mu.Unlock()
	for _, t := range terminals {
		t.Kill()
	}
	for _, t := range terminals {
		select {
		case <-t.Done():
		case <-time.After(killGrace + time.Second):
		}
	}
}

// Holding returns the id of the running terminal that pid was started in, however deep, or "".
func (m *Manager) Holding(pid int) string {
	roots := map[int]string{}
	m.mu.Lock()
	for id, t := range m.terminals {
		if !t.Info().Exited {
			roots[t.cmd.Process.Pid] = id
		}
	}
	m.mu.Unlock()
	if len(roots) == 0 {
		return ""
	}
	for _, holder := range lineage(pid) {
		if id, found := roots[holder]; found {
			return id
		}
	}
	return ""
}
