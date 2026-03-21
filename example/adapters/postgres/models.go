package postgres

import (
	"time"

	"github.com/google/uuid"

	"platform-lab/example/domain"
)

type ArticleRow struct {
	ID        uuid.UUID `db:"id"`
	Title     string    `db:"title"`
	Body      string    `db:"body"`
	Author    string    `db:"author"`
	Status    string    `db:"status"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

func (r ArticleRow) ToDomain() domain.Article {
	return domain.RestoreArticle(
		r.ID, r.Title, r.Body, r.Author,
		domain.ArticleStatus(r.Status),
		r.CreatedAt, r.UpdatedAt,
	)
}

func FromDomain(a domain.Article) ArticleRow {
	return ArticleRow{
		ID:        a.ID(),
		Title:     a.Title(),
		Body:      a.Body(),
		Author:    a.Author(),
		Status:    string(a.Status()),
		CreatedAt: a.CreatedAt(),
		UpdatedAt: a.UpdatedAt(),
	}
}