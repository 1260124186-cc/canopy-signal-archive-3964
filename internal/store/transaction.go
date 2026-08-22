package store

import (
	"context"
	"sync"
)

type MemoryTransaction struct {
	mu         sync.Mutex
	committed  bool
	rolledBack bool
}

func NewTransaction() *MemoryTransaction { return &MemoryTransaction{} }
func (t *MemoryTransaction) Commit(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.rolledBack {
		return context.Canceled
	}
	t.committed = true
	return nil
}
func (t *MemoryTransaction) Rollback(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.committed {
		return context.Canceled
	}
	t.rolledBack = true
	return nil
}
func (t *MemoryTransaction) Committed() bool  { t.mu.Lock(); defer t.mu.Unlock(); return t.committed }
func (t *MemoryTransaction) RolledBack() bool { t.mu.Lock(); defer t.mu.Unlock(); return t.rolledBack }
func RunTransaction(ctx context.Context, t Transaction, work func() error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := work(); err != nil {
		_ = t.Rollback(ctx)
		return err
	}
	return t.Commit(ctx)
}
