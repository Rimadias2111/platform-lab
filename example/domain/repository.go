package domain

import (
	"context"

	"github.com/google/uuid"
)

type ArticleFilter struct {
	Author *string
	Status *ArticleStatus
	Limit  int
	Offset int
}

type ArticleRepository interface {
	Create(ctx context.Context, article Article) error
	GetByID(ctx context.Context, id uuid.UUID) (Article, error)
	List(ctx context.Context, filter ArticleFilter) ([]Article, error)
	Update(ctx context.Context, article Article) error
	Delete(ctx context.Context, id uuid.UUID) error
}
