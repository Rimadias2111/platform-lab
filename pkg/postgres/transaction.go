package postgres

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"

	"github.com/jackc/pgx/v5"
)

type TransactionProvider[S any] interface {
	Transact(ctx context.Context, fn func(store S) error) error
}

type TxProvider[S any] struct {
	db           *DB
	storeFactory func(tx pgx.Tx) S
}

func NewTxProvider[S any](db *DB, storeFactory func(tx pgx.Tx) S) *TxProvider[S] {
	return &TxProvider[S]{db: db, storeFactory: storeFactory}
}

func (p *TxProvider[S]) Transact(ctx context.Context, fn func(store S) error) error {
	return p.db.WithTx(ctx, func(tx pgx.Tx) error {
		return fn(p.storeFactory(tx))
	})
}

func (db *DB) WithTx(ctx context.Context, fn func(tx pgx.Tx) error) (err error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres: begin tx: %w", err)
	}

	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback(ctx)
			err = fmt.Errorf("panic in transaction: %v\nstack: %s", r, debug.Stack())
			return
		}

		if err != nil {
			if rollbackErr := tx.Rollback(ctx); rollbackErr != nil {
				err = errors.Join(err, rollbackErr)
			}
		} else {
			err = tx.Commit(ctx)
		}
	}()

	err = fn(tx)
	return err
}
