package store

import (
	"context"
	"sync"

	"github.com/mari-labs/wallet/services/auth/internal/app"
)

type Memory struct {
	mu     sync.RWMutex
	tokens map[string]app.Token
}

func NewMemory() *Memory {
	return &Memory{
		tokens: make(map[string]app.Token),
	}
}

func (m *Memory) Save(_ context.Context, token string, data app.Token) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tokens[token] = data
	return nil
}

func (m *Memory) Find(_ context.Context, token string) (*app.Token, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	data, ok := m.tokens[token]
	if !ok {
		return nil, ErrTokenNotFound
	}
	return &data, nil
}

func (m *Memory) Delete(_ context.Context, token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.tokens, token)
	return nil
}
