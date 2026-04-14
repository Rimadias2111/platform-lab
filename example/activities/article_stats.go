package activities

import (
	"context"
	"fmt"

	"platform-lab/example/app/query"
	"platform-lab/pkg/cqrs"
)

type ArticleActivities struct {
	GetStats cqrs.QueryHandler[query.GetArticleStats, query.ArticleStats]
}

func (a *ArticleActivities) CollectStats(ctx context.Context, input query.GetArticleStats) (query.ArticleStats, error) {
	return a.GetStats.Handle(ctx, input)
}

func (a *ArticleActivities) PrintStats(_ context.Context, stats query.ArticleStats) error {
	fmt.Printf("\n=== Article Stats [%s] ===\n", stats.ArticleID)
	fmt.Printf("Views:  %d\n", stats.Views)
	fmt.Printf("Likes:  %d\n", stats.Likes)
	fmt.Printf("Shares: %d\n", stats.Shares)
	if stats.Boosted {
		fmt.Println("** BOOSTED **")
	}
	fmt.Println("==============================")
	return nil
}
