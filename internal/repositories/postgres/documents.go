package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/internal/domains/apperrs"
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

func (r *documentsRepo) CreateJSONDocument(ctx context.Context, document *domains.Document) error {
	return r.createDocument(ctx, document, domains.DocumentStatusOK)
}

func (r *documentsRepo) CreateFileDocument(ctx context.Context, document *domains.Document) error {
	return r.createDocument(ctx, document, domains.DocumentStatusUploading)
}

func (r *documentsRepo) createDocument(ctx context.Context, document *domains.Document, status string) error {
	// Keep unmatched logins as NULL so a single unknown recipient prevents the entire insert.
	const query = `WITH recipients AS (
		SELECT DISTINCT u.id
		FROM unnest($10::text[]) AS requested(login)
		LEFT JOIN users u ON u.login = requested.login
	), created AS (
		INSERT INTO documents (id, user_id, name, is_public, is_file, size, mime, json_body, status)
		SELECT $1, $2, $3, $4, $5, $6, $7, $8, $9
		WHERE NOT EXISTS (SELECT 1 FROM recipients WHERE id IS NULL)
		RETURNING id, etag, status, created_at, updated_at
	), granted AS (
		INSERT INTO document_grants (document_id, user_id)
		SELECT created.id, recipients.id FROM created CROSS JOIN recipients
	)
	SELECT id, etag, status, created_at, updated_at FROM created`

	err := r.psql.QueryRow(ctx, query, uuid.New(), document.UserID, document.Name, document.IsPublic,
		document.IsFile, document.Size, document.Mime, document.JSONBody, status, document.LoginsGrant,
	).Scan(&document.ID, &document.Etag, &document.Status, &document.CreatedAt, &document.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return apperrs.ErrRequestValidation
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" && pgErr.ConstraintName == "document_grants_user_id_fkey" {
		return apperrs.ErrRequestValidation
	}
	return errs.NewStack(err)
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

	// A delayed recovery job must not resurrect a document already being deleted.
	if status != nil && *status == domains.DocumentStatusOK {
		query += " AND status = 'UPLOADING'"
	} else if status != nil && *status == domains.DocumentStatusDeleting {
		query += " AND status = 'OK'"
	}

	result, err := r.psql.Exec(ctx, query, args...)
	if err == nil && result.RowsAffected() == 0 {
		return ErrNotFound
	}
	if err != nil {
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

func (r *documentsRepo) GetDocsList(ctx context.Context, viewerID, ownerID, limit int, key, value string, withFilter bool) ([]domains.Doc, error) {
	query := `
		SELECT
			d.id,
			d.name,
			d.mime,
			d.is_public,
			d.is_file,
			d.created_at,
			COALESCE(
				ARRAY_AGG(u.login ORDER BY u.login) FILTER (WHERE u.login IS NOT NULL),
				'{}'
			) AS grant_logins
		FROM documents d
		LEFT JOIN document_grants g ON g.document_id = d.id
		LEFT JOIN users u ON u.id = g.user_id
		WHERE d.user_id = $1 AND d.status = 'OK'
		  AND (d.user_id = $2 OR d.is_public OR EXISTS (
			SELECT 1 FROM document_grants access_grant
			WHERE access_grant.document_id = d.id AND access_grant.user_id = $2
		  ))
	`
	args := []any{ownerID, viewerID}

	if withFilter {
		switch key {
		case "name":
			query += " AND d.name = $3"
			args = append(args, value)
		case "id":
			id, err := uuid.Parse(value)
			if err != nil {
				return nil, apperrs.ErrRequestValidation
			}
			query += " AND d.id = $3"
			args = append(args, id)
		case "created_at":
			createdAt, err := time.Parse(time.RFC3339Nano, value)
			if err != nil {
				return nil, apperrs.ErrRequestValidation
			}
			query += " AND d.created_at = $3"
			args = append(args, createdAt)
		default:
			return nil, ErrFilterKey
		}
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

	const query = `DELETE FROM documents WHERE id = ANY($1) AND status IN ('UPLOADING', 'DELETING')`

	if _, err := r.psql.Exec(ctx, query, ids); err != nil {
		return errs.NewStack(err)
	}

	return nil
}

func (r *documentsRepo) GetZombieDocuments(ctx context.Context, timeout time.Duration) ([]domains.Document, error) {
	cutoff := time.Now().UTC().Add(-timeout)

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
