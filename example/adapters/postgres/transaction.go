package postgres

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"

	"github.com/jackc/pgx/v5"

	"platform-lab/example/domain"
	pg "platform-lab/pkg/postgres"
)

type TxProvider struct {
	db *pg.DB
}

func NewTxProvider(db *pg.DB) *TxProvider {
	return &TxProvider{db: db}
}

func (p *TxProvider) Transact(ctx context.Context, fn func(store domain.Store) error) error {
	return runInTx(ctx, p.db, func(tx pgx.Tx) error {
		store := domain.Store{
			Article: NewArticleRepository(tx),
		}
		return fn(store)
	})
}

func runInTx(ctx context.Context, db *pg.DB, fn func(tx pgx.Tx) error) (err error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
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
