package main

import (
	"context"
	"fmt"
	"log"
	"os"

	adapter "platform-lab/example/adapters/postgres"
	"platform-lab/example/app"
	"platform-lab/example/app/command"
	"platform-lab/example/app/query"
	"platform-lab/example/domain"
	"platform-lab/pkg/cqrs"
	"platform-lab/pkg/postgres"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/articles?sslmode=disable"
	}

	db, err := postgres.New(dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := adapter.NewArticleRepository(db.Pool)
	txProvider := adapter.NewTxProvider(db)

	logger := log.New(os.Stdout, "[article] ", log.LstdFlags)

	application := app.App{
		Commands: app.Commands{
			CreateArticle: cqrs.ApplyCommandMiddleware(
				command.NewCreateArticleHandler(repo),
				cqrs.LoggingCommand[command.CreateArticle, domain.Article](logger, "CreateArticle"),
			),
			PublishArticle: cqrs.ApplyCommandMiddleware(
				command.NewPublishArticleHandler(txProvider),
				cqrs.LoggingCommand[command.PublishArticle, domain.Article](logger, "PublishArticle"),
			),
			DeleteArticle: command.NewDeleteArticleHandler(repo),
		},
		Queries: app.Queries{
			GetArticle:   query.NewGetArticleHandler(repo),
			ListArticles: query.NewListArticlesHandler(repo),
		},
	}

	ctx := context.Background()

	article, err := application.Commands.CreateArticle.Handle(ctx, command.CreateArticle{
		Title:  "Hello CQRS",
		Body:   "This is a template example",
		Author: "rimadias",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created: %s — %s\n", article.ID(), article.Title())

	published, err := application.Commands.PublishArticle.Handle(ctx, command.PublishArticle{
		ID: article.ID(),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Published: %s — status: %s\n", published.ID(), published.Status())

	articles, err := application.Queries.ListArticles.Handle(ctx, query.ListArticles{
		Limit: 10,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Total articles: %d\n", len(articles))
}