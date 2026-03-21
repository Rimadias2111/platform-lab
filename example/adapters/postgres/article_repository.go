package postgres

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"

	"platform-lab/example/domain"
	pg "platform-lab/pkg/postgres"
)

const articleTable = "articles"

var articleColumns = []string{"id", "title", "body", "author", "status", "created_at", "updated_at"}

type ArticleRepository struct {
	q     pg.Querier
	table string
}

func NewArticleRepository(q pg.Querier) *ArticleRepository {
	return &ArticleRepository{q: q, table: articleTable}
}

func (r *ArticleRepository) selectBase() sq.SelectBuilder {
	return pg.QueryBuilder.Select(articleColumns...).From(r.table)
}

func (r *ArticleRepository) scanRow(row interface{ Scan(dest ...any) error }) (domain.Article, error) {
	var ar ArticleRow
	err := row.Scan(&ar.ID, &ar.Title, &ar.Body, &ar.Author, &ar.Status, &ar.CreatedAt, &ar.UpdatedAt)
	if err != nil {
		return domain.Article{}, pg.HandleError(err)
	}
	return ar.ToDomain(), nil
}

func (r *ArticleRepository) Create(ctx context.Context, article domain.Article) error {
	sql, args, err := pg.QueryBuilder.
		Insert(r.table).
		SetMap(map[string]interface{}{
			"id":         article.ID(),
			"title":      article.Title(),
			"body":       article.Body(),
			"author":     article.Author(),
			"status":     string(article.Status()),
			"created_at": article.CreatedAt(),
			"updated_at": article.UpdatedAt(),
		}).
		ToSql()
	if err != nil {
		return fmt.Errorf("article create build: %w", err)
	}

	_, err = r.q.Exec(ctx, sql, args...)
	return pg.HandleError(err)
}

func (r *ArticleRepository) GetByID(ctx context.Context, id uuid.UUID) (domain.Article, error) {
	sql, args, err := r.selectBase().
		Where("id = ?", id).
		ToSql()
	if err != nil {
		return domain.Article{}, fmt.Errorf("article get build: %w", err)
	}

	return r.scanRow(r.q.QueryRow(ctx, sql, args...))
}

func (r *ArticleRepository) List(ctx context.Context, filter domain.ArticleFilter) ([]domain.Article, error) {
	qb := r.selectBase().OrderBy("created_at DESC")

	if filter.Author != nil {
		qb = qb.Where("author = ?", *filter.Author)
	}
	if filter.Status != nil {
		qb = qb.Where("status = ?", string(*filter.Status))
	}
	if filter.Limit > 0 {
		qb = qb.Limit(uint64(filter.Limit))
	}
	if filter.Offset > 0 {
		qb = qb.Offset(uint64(filter.Offset))
	}

	sql, args, err := qb.ToSql()
	if err != nil {
		return nil, fmt.Errorf("article list build: %w", err)
	}

	rows, err := r.q.Query(ctx, sql, args...)
	if err != nil {
		return nil, pg.HandleError(err)
	}
	defer rows.Close()

	var articles []domain.Article
	for rows.Next() {
		a, err := r.scanRow(rows)
		if err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}

	return articles, nil
}

func (r *ArticleRepository) Update(ctx context.Context, article domain.Article) error {
	sql, args, err := pg.QueryBuilder.
		Update(r.table).
		SetMap(map[string]interface{}{
			"title":      article.Title(),
			"body":       article.Body(),
			"author":     article.Author(),
			"status":     string(article.Status()),
			"updated_at": article.UpdatedAt(),
		}).
		Where("id = ?", article.ID()).
		ToSql()
	if err != nil {
		return fmt.Errorf("article update build: %w", err)
	}

	_, err = r.q.Exec(ctx, sql, args...)
	return pg.HandleError(err)
}

func (r *ArticleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	sql, args, err := pg.QueryBuilder.
		Delete(r.table).
		Where("id = ?", id).
		ToSql()
	if err != nil {
		return fmt.Errorf("article delete build: %w", err)
	}

	_, err = r.q.Exec(ctx, sql, args...)
	return pg.HandleError(err)
}