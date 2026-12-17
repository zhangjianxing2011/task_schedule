package service

import (
	"sync"
	"time"
)

type UserSessionState struct {
	UserID    uint
	ChatID    string
	Step      string // "WAIT_DOMAIN", "WAIT_TODO_TITLE", "WAIT_TODO_DATE"
	Data      map[string]string
	ExpiresAt time.Time
}

type TelegramSessionManager struct {
	mu       sync.RWMutex
	sessions map[string]*UserSessionState // key is ChatID
}

var GlobalTelegramSession = NewTelegramSessionManager()

func NewTelegramSessionManager() *TelegramSessionManager {
	m := &TelegramSessionManager{
		sessions: make(map[string]*UserSessionState),
	}
	// Background cleanup of expired sessions every 30 seconds
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		for range ticker.C {
			m.cleanupExpired()
		}
	}()
	return m
}

func (m *TelegramSessionManager) Set(chatID string, state *UserSessionState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if state.Data == nil {
		state.Data = make(map[string]string)
	}
	m.sessions[chatID] = state
}

func (m *TelegramSessionManager) Get(chatID string) (*UserSessionState, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.sessions[chatID]
	if !ok {
		return nil, false
	}
	if time.Now().After(s.ExpiresAt) {
		return nil, false
	}
	return s, true
}

func (m *TelegramSessionManager) HasExpired(chatID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.sessions[chatID]
	if !ok {
		return false
	}
	return time.Now().After(s.ExpiresAt)
}

func (m *TelegramSessionManager) Clear(chatID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, chatID)
}

func (m *TelegramSessionManager) cleanupExpired() {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	for k, v := range m.sessions {
		if now.After(v.ExpiresAt) {
			delete(m.sessions, k)
		}
	}
}
