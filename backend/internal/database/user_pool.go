package database

import (
	"sync"

	"github.com/jmoiron/sqlx"
)

// UserPool mantém conexões SQL Server abertas por usuário autenticado.
type UserPool struct {
	mu    sync.RWMutex
	conns map[string]*sqlx.DB
}

func NewUserPool() *UserPool {
	return &UserPool{
		conns: make(map[string]*sqlx.DB),
	}
}

func (p *UserPool) Set(userID string, db *sqlx.DB) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if old, ok := p.conns[userID]; ok && old != db {
		_ = old.Close()
	}
	p.conns[userID] = db
}

func (p *UserPool) Get(userID string) (*sqlx.DB, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	db, ok := p.conns[userID]
	return db, ok
}

func (p *UserPool) Remove(userID string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if db, ok := p.conns[userID]; ok {
		_ = db.Close()
		delete(p.conns, userID)
	}
}

func (p *UserPool) CloseAll() {
	p.mu.Lock()
	defer p.mu.Unlock()

	for userID, db := range p.conns {
		_ = db.Close()
		delete(p.conns, userID)
	}
}
