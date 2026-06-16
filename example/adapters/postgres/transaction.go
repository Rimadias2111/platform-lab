package postgres

import (
	"github.com/jackc/pgx/v5"

	"platform-lab/example/domain"
	pg "platform-lab/pkg/postgres"
)

func NewTxProvider(db *pg.DB) domain.TxManager {
	return pg.NewTxProvider(db, func(tx pgx.Tx) domain.Store {
		return domain.Store{
			Article: NewArticleRepository(tx),
		}
	})
}