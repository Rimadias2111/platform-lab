package command

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"platform-lab/example/domain"
	"platform-lab/pkg/cqrs"
)

type PublishArticle struct {
	ID uuid.UUID
}

type PublishArticleHandler struct {
	tx domain.TxManager
}

func NewPublishArticleHandler(tx domain.TxManager) cqrs.CommandHandler[PublishArticle, domain.Article] {
	return &PublishArticleHandler{tx: tx}
}

func (h *PublishArticleHandler) Handle(ctx context.Context, cmd PublishArticle) (domain.Article, error) {
	var result domain.Article

	err := h.tx.Transact(ctx, func(store domain.Store) error {
		article, err := store.Article.GetByID(ctx, cmd.ID)
		if err != nil {
			return fmt.Errorf("publish article: %w", err)
		}

		article.Publish()

		if err := store.Article.Update(ctx, article); err != nil {
			return fmt.Errorf("publish article: %w", err)
		}

		result = article
		return nil
	})

	return result, err
}