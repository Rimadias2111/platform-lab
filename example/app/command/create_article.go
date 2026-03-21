package command

import (
	"context"

	"platform-lab/example/domain"
	"platform-lab/pkg/cqrs"
)

type CreateArticle struct {
	Title  string
	Body   string
	Author string
}

type CreateArticleHandler struct {
	repo domain.ArticleRepository
}

func NewCreateArticleHandler(repo domain.ArticleRepository) cqrs.CommandHandler[CreateArticle, domain.Article] {
	return &CreateArticleHandler{repo: repo}
}

func (h *CreateArticleHandler) Handle(ctx context.Context, cmd CreateArticle) (domain.Article, error) {
	article := domain.NewArticle(cmd.Title, cmd.Body, cmd.Author)

	if err := h.repo.Create(ctx, article); err != nil {
		return domain.Article{}, err
	}

	return article, nil
}