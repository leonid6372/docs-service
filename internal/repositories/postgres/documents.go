package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/pkg/errs"
)

type documentsRepo struct {
	psql *pgxpool.Pool
}

func NewDocumentsRepo(pool *pgxpool.Pool) domains.DocumentsRepo {
	return &documentsRepo{
		psql: pool,
	}
}

// CreateJSONDocument write data about document in postgres with OK status.
func (r *documentsRepo) CreateJSONDocument(ctx context.Context, document *domains.Document) error {
	query := `INSERT INTO documents (user_id, name, is_public, is_file, size, mime, json_body, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'OK') RETURNING id, created_at`

	if err := r.psql.QueryRow(
		ctx,
		query,
		document.UserID,
		document.Name,
		document.IsPublic,
		document.IsFile,
		document.Size,
		document.Mime,
		document.JSONBody,
	).Scan(&document.ID, &document.CreatedAt); err != nil {
		return errs.NewStack(err)
	}

	return nil
}

// CreateFileDocument write data about document in postgres with UPLOADING status.
func (r *documentsRepo) CreateFileDocument(ctx context.Context, document *domains.Document) error {
	query := `INSERT INTO documents (user_id, name, is_public, is_file, size, mime, etag, json_body)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id, created_at`

	if err := r.psql.QueryRow(
		ctx,
		query,
		document.UserID,
		document.Name,
		document.IsPublic,
		document.IsFile,
		document.Size,
		document.Mime,
		document.Etag,
		document.JSONBody,
	).Scan(&document.ID, &document.CreatedAt); err != nil {
		return errs.NewStack(err)
	}

	return nil
}

func (r *documentsRepo) UpdateDocumentEtagAndStatus(ctx context.Context, id uuid.UUID, etag, status string) error {
	query := `UPDATE documents SET etag = $1, status = $2 WHERE id = $3`

	if _, err := r.psql.Exec(ctx, query, etag, status, id); err != nil {
		return errs.NewStack(err)
	}

	return nil
}

func (r *documentsRepo) GetDocumentByID(ctx context.Context, id uuid.UUID) (*domains.Document, error) {
	query := `SELECT
				d.id,
				d.user_id,
				d.name,
				d.is_public,
				d.is_file,
				d.size,
				d.mime,
				d.etag,
				d.json_body,
				d.status,
				d.created_at,
				COALESCE(
					ARRAY_AGG(g.user_id ORDER BY g.user_id) FILTER (WHERE g.user_id IS NOT NULL),
					'{}'
				) AS grant_user_ids
			FROM documents d
			LEFT JOIN document_grants g ON g.document_id = d.id
			WHERE d.id = $1
			GROUP BY d.id
			ORDER BY d.created_at DESC, d.id;`

	document := &Document{}
	err := r.psql.QueryRow(ctx, query, id).Scan(
		&document.ID,
		&document.UserID,
		&document.Name,
		&document.IsPublic,
		&document.IsFile,
		&document.Size,
		&document.Mime,
		&document.Etag,
		&document.JSONBody,
		&document.Status,
		&document.CreatedAt,
		&document.Grant,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return document.ToDomain(), nil
}

func (r *documentsRepo) GetDocumentsList(ctx context.Context, login, filterKey, filterValue string, limit int) ([]*domains.Document, error) {
	return nil, nil
}

func (r *documentsRepo) DeleteDocumentByID(ctx context.Context, userID int, documentID uuid.UUID) error {
	return nil
}

// func (r *documentsRepo) CleanUpCacheByDocumentIDs(ctx context.Context, ids []uuid.UUID) {
// 	for _, id := range ids {
// 		r.cache.Delete(id.String())
// 	}
// }
