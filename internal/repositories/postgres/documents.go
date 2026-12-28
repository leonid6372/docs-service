package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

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
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'OK') RETURNING id, created_at, updated_at`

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
	).Scan(&document.ID, &document.CreatedAt, &document.UpdatedAt); err != nil {
		return errs.NewStack(err)
	}

	return nil
}

// CreateFileDocument write data about document in postgres with UPLOADING status.
func (r *documentsRepo) CreateFileDocument(ctx context.Context, document *domains.Document) error {
	query := `INSERT INTO documents (user_id, name, is_public, is_file, size, mime, etag, json_body)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id, created_at, updated_at`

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
	).Scan(&document.ID, &document.CreatedAt, &document.UpdatedAt); err != nil {
		return errs.NewStack(err)
	}

	return nil
}

// UpdateDocumentEtagAndStatus updates only not nil values.
func (r *documentsRepo) UpdateDocumentEtagAndStatus(ctx context.Context, id uuid.UUID, etag, status *string) error {
	if etag == nil && status == nil {
		return nil
	}

	args := make([]any, 0, 3)
	sets := make([]string, 0, 3)

	if etag != nil {
		args = append(args, *etag)
		sets = append(sets, fmt.Sprintf("etag = $%d", len(args)))
	}

	if status != nil {
		args = append(args, *status)
		sets = append(sets, fmt.Sprintf("status = $%d", len(args)))
	}

	sets = append(sets, "updated_at = now()")

	args = append(args, id)
	query := fmt.Sprintf("UPDATE documents SET %s WHERE id = $%d", strings.Join(sets, ", "), len(args))

	if _, err := r.psql.Exec(ctx, query, args...); err != nil {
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
				d.updated_at,
				COALESCE(
					ARRAY_AGG(g.user_id ORDER BY g.user_id) FILTER (WHERE g.user_id IS NOT NULL),
					'{}'
				) AS grant_user_ids
			FROM documents d
			LEFT JOIN document_grants g ON g.document_id = d.id
			WHERE d.id = $1 AND d.status = 'OK'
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
		&document.UpdatedAt,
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

func (r *documentsRepo) GetDocsList(ctx context.Context, userID, limit int, key, value string, withFilter bool) ([]domains.Doc, error) {
	// Whitelist sortable/filterable columns to prevent injection via key.
	allowedColumns := map[string]string{
		"name":       "d.name",
		"created_at": "d.created_at",
		"id":         "d.id",
	}

	query := `
		SELECT
			d.id,
			d.name,
			d.mime,
			d.is_public,
			d.is_file,
			d.created_at,
			COALESCE(
				ARRAY_AGG(g.user_id ORDER BY g.user_id) FILTER (WHERE g.user_id IS NOT NULL),
				'{}'
			) AS grant_user_ids
		FROM documents d
		LEFT JOIN document_grants g ON g.document_id = d.id
		WHERE d.user_id = $1
	`
	args := []any{userID}

	if withFilter {
		col, ok := allowedColumns[key]
		if !ok {
			return nil, ErrFilterKey
		}
		args = append(args, value)
		query += fmt.Sprintf(` AND %s = $%d`, col, len(args))
	}

	args = append(args, limit)
	query += fmt.Sprintf(` GROUP BY d.id ORDER BY d.created_at DESC, d.id LIMIT $%d`, len(args))

	rows, err := r.psql.Query(ctx, query, args...)
	if err != nil {
		return nil, errs.NewStack(err)
	}
	defer rows.Close()

	docs := make([]domains.Doc, 0)
	for rows.Next() {
		var doc domains.Doc
		var grant []string
		if err := rows.Scan(
			&doc.ID,
			&doc.Name,
			&doc.Mime,
			&doc.IsPublic,
			&doc.IsFile,
			&doc.CreatedAt,
			&grant,
		); err != nil {
			return nil, errs.NewStack(err)
		}
		doc.LoginsGrant = grant
		docs = append(docs, doc)
	}

	if err := rows.Err(); err != nil {
		return nil, errs.NewStack(err)
	}

	return docs, nil
}

func (r *documentsRepo) DeleteDocumentByIDs(ctx context.Context, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}

	const query = `DELETE FROM documents WHERE id = ANY($1)`

	if _, err := r.psql.Exec(ctx, query, ids); err != nil {
		return errs.NewStack(err)
	}

	return nil
}

func (r *documentsRepo) GetZombieDocuments(ctx context.Context, timeout time.Duration) ([]domains.Document, error) {
	cutoff := time.Now().Add(-timeout)

	const query = `
		SELECT
			id,
			user_id,
			name,
			is_public,
			is_file,
			size,
			mime,
			etag,
			json_body,
			status,
			created_at,
			updated_at
		FROM documents
		WHERE status IN ('UPLOADING', 'DELETING')
		  AND updated_at < $1
	`

	rows, err := r.psql.Query(ctx, query, cutoff)
	if err != nil {
		return nil, errs.NewStack(err)
	}
	defer rows.Close()

	docs := make([]domains.Document, 0)
	for rows.Next() {
		doc := domains.Document{}
		if err := rows.Scan(
			&doc.ID,
			&doc.UserID,
			&doc.Name,
			&doc.IsPublic,
			&doc.IsFile,
			&doc.Size,
			&doc.Mime,
			&doc.Etag,
			&doc.JSONBody,
			&doc.Status,
			&doc.CreatedAt,
			&doc.UpdatedAt,
		); err != nil {
			return nil, errs.NewStack(err)
		}
		docs = append(docs, doc)
	}

	if err := rows.Err(); err != nil {
		return nil, errs.NewStack(err)
	}

	return docs, nil
}
