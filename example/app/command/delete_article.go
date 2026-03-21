package command

import (
	"context"

	"github.com/google/uuid"

	"platform-lab/example/domain"
	"platform-lab/pkg/cqrs"
)

type DeleteArticle struct {
	ID uuid.UUID
}

type DeleteArticleHandler struct {
	repo domain.ArticleRepository
}

func NewDeleteArticleHandler(repo domain.ArticleRepository) cqrs.CommandHandler[DeleteArticle, struct{}] {
	return &DeleteArticleHandler{repo: repo}
}

func (h *DeleteArticleHandler) Handle(ctx context.Context, cmd DeleteArticle) (struct{}, error) {
	return struct{}{}, h.repo.Delete(ctx, cmd.ID)
}