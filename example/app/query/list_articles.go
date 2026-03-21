package query

import (
	"context"

	"platform-lab/example/domain"
	"platform-lab/pkg/cqrs"
)

type ListArticles struct {
	Author *string
	Status *domain.ArticleStatus
	Limit  int
	Offset int
}

type ListArticlesHandler struct {
	repo domain.ArticleRepository
}

func NewListArticlesHandler(repo domain.ArticleRepository) cqrs.QueryHandler[ListArticles, []domain.Article] {
	return &ListArticlesHandler{repo: repo}
}

func (h *ListArticlesHandler) Handle(ctx context.Context, q ListArticles) ([]domain.Article, error) {
	return h.repo.List(ctx, domain.ArticleFilter{
		Author: q.Author,
		Status: q.Status,
		Limit:  q.Limit,
		Offset: q.Offset,
	})
}