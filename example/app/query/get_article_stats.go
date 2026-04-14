package query

import (
	"context"
	"math/rand"

	"github.com/google/uuid"

	"platform-lab/pkg/cqrs"
)

type ArticleStats struct {
	ArticleID uuid.UUID
	Views     int
	Likes     int
	Shares    int
	Boosted   bool
}

type GetArticleStats struct {
	ArticleID uuid.UUID
	Boosted   bool
}

type GetArticleStatsHandler struct{}

func NewGetArticleStatsHandler() cqrs.QueryHandler[GetArticleStats, ArticleStats] {
	return &GetArticleStatsHandler{}
}

func (h *GetArticleStatsHandler) Handle(_ context.Context, q GetArticleStats) (ArticleStats, error) {
	return ArticleStats{
		ArticleID: q.ArticleID,
		Views:     rand.Intn(10000),
		Likes:     rand.Intn(500),
		Shares:    rand.Intn(100),
		Boosted:   q.Boosted,
	}, nil
}