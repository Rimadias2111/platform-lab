package domain

import (
	"time"

	"github.com/google/uuid"
)

type ArticleStatus string

const (
	ArticleStatusDraft     ArticleStatus = "draft"
	ArticleStatusPublished ArticleStatus = "published"
	ArticleStatusArchived  ArticleStatus = "archived"
)

type Article struct {
	id        uuid.UUID
	title     string
	body      string
	author    string
	status    ArticleStatus
	createdAt time.Time
	updatedAt time.Time
}

func NewArticle(title, body, author string) Article {
	now := time.Now()
	return Article{
		id:        uuid.New(),
		title:     title,
		body:      body,
		author:    author,
		status:    ArticleStatusDraft,
		createdAt: now,
		updatedAt: now,
	}
}

// RestoreArticle reconstructs an Article from persistence (no validation, no defaults).
func RestoreArticle(id uuid.UUID, title, body, author string, status ArticleStatus, createdAt, updatedAt time.Time) Article {
	return Article{
		id:        id,
		title:     title,
		body:      body,
		author:    author,
		status:    status,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

func (a Article) ID() uuid.UUID          { return a.id }
func (a Article) Title() string           { return a.title }
func (a Article) Body() string            { return a.body }
func (a Article) Author() string          { return a.author }
func (a Article) Status() ArticleStatus   { return a.status }
func (a Article) CreatedAt() time.Time    { return a.createdAt }
func (a Article) UpdatedAt() time.Time    { return a.updatedAt }

func (a *Article) Publish() {
	a.status = ArticleStatusPublished
	a.updatedAt = time.Now()
}

func (a *Article) Archive() {
	a.status = ArticleStatusArchived
	a.updatedAt = time.Now()
}
