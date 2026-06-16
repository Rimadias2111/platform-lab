package domain

import "platform-lab/pkg/postgres"

type Store struct {
	Article ArticleRepository
}

type TxManager = postgres.TransactionProvider[Store]