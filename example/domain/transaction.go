package domain

import "context"

type Store struct {
	Article ArticleRepository
}

type TxManager interface {
	Transact(ctx context.Context, fn func(store Store) error) error
}
