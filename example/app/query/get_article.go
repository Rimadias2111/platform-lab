package query

import (
	"context"

	"github.com/google/uuid"

	"platform-lab/example/domain"
	"platform-lab/pkg/cqrs"
)

type GetArticle struct {
	ID uuid.UUID
}

type GetArticleHandler struct {
	repo domain.ArticleRepository
}

func NewGetArticleHandler(repo domain.ArticleRepository) cqrs.QueryHandler[GetArticle, domain.Article] {
	return &GetArticleHandler{repo: repo}
}

func (h *GetArticleHandler) Handle(ctx context.Context, q GetArticle) (domain.Article, error) {
	return h.repo.GetByID(ctx, q.ID)
}