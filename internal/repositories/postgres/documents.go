package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/pkg/errs"
	"github.com/leonid6372/docs-service/pkg/lrucache"
)

type documentsRepo struct {
	psql  *pgxpool.Pool
	cache *lrucache.LRUCache
}

func NewDocumentsRepo(pool *pgxpool.Pool, cache *lrucache.LRUCache) domains.DocumentsRepo {
	return &documentsRepo{
		psql:  pool,
		cache: cache,
	}
}

func (r *documentsRepo) CreateDocument(ctx context.Context, document *domains.Document) error {
	query := `INSERT INTO documents (id, user_id, name, is_public, is_file, size, mime, etag, json_body)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	_, err := r.psql.Exec(
		ctx,
		query,
		document.ID,
		document.UserID,
		document.Name,
		document.IsPublic,
		document.IsFile,
		document.Size,
		document.Mime,
		document.Etag,
		document.JSONBody,
	)
	if err != nil {
		return errs.NewStack(err)
	}

	return nil
}

func (r *documentsRepo) GetDocumentByID(ctx context.Context, userID int, documentID uuid.UUID) (*domains.Document, error) {
	return nil, nil
}

func (r *documentsRepo) GetDocumentsList(ctx context.Context, login, filterKey, filterValue string, limit int) ([]*domains.Document, error) {
	return nil, nil
}

func (r *documentsRepo) DeleteDocumentByID(ctx context.Context, userID int, documentID uuid.UUID) error {
	return nil
}

func (r *documentsRepo) CleanUpCacheByDocumentIDs(ctx context.Context, ids []uuid.UUID) {
	for _, id := range ids {
		r.cache.Delete(id.String())
	}
}
