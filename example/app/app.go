package app

import (
	"platform-lab/example/domain"
	"platform-lab/pkg/cqrs"

	"platform-lab/example/app/command"
	"platform-lab/example/app/query"
)

type Commands struct {
	CreateArticle  cqrs.CommandHandler[command.CreateArticle, domain.Article]
	PublishArticle cqrs.CommandHandler[command.PublishArticle, domain.Article]
	DeleteArticle  cqrs.CommandHandler[command.DeleteArticle, struct{}]
}

type Queries struct {
	GetArticle      cqrs.QueryHandler[query.GetArticle, domain.Article]
	ListArticles    cqrs.QueryHandler[query.ListArticles, []domain.Article]
	GetArticleStats cqrs.QueryHandler[query.GetArticleStats, query.ArticleStats]
}

type App struct {
	Commands Commands
	Queries  Queries
}

func New(repo domain.ArticleRepository, tx domain.TxManager) App {
	return App{
		Commands: Commands{
			CreateArticle:  command.NewCreateArticleHandler(repo),
			PublishArticle: command.NewPublishArticleHandler(tx),
			DeleteArticle:  command.NewDeleteArticleHandler(repo),
		},
		Queries: Queries{
			GetArticle:      query.NewGetArticleHandler(repo),
			ListArticles:    query.NewListArticlesHandler(repo),
			GetArticleStats: query.NewGetArticleStatsHandler(),
		},
	}
}
