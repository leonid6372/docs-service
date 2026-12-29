package postgres

import (
	"context"
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/internal/domains/apperrs"
)

func TestDocumentLifecycle(t *testing.T) {
	dsn := os.Getenv("DOCS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set DOCS_TEST_DATABASE_URL to run the PostgreSQL integration test")
	}
	ctx := t.Context()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := pgx.Identifier{"docs_test_" + uuid.NewString()}.Sanitize()
	cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "SET search_path TO "+schema)
		return err
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := pool.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	}()

	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()
	const migrations = "../../../migrations"
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	if err := goose.Up(db, migrations); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO users (login, password_hash) VALUES ('owner','x'), ('guest','y'), ('other','z')"); err != nil {
		t.Fatal(err)
	}
	repo := NewDocumentsRepo(pool)
	doc := &domains.Document{UserID: 1, Name: "shared", Mime: "application/json", JSONBody: []byte("{}"), Grant: []int{2, 2}}
	if err := repo.CreateJSONDocument(ctx, doc); err != nil {
		t.Fatal(err)
	}
	got, err := repo.GetDocumentByID(ctx, doc.ID)
	if err != nil || doc.ID == uuid.Nil || !slices.Equal(got.Grant, []int{2}) || string(got.JSONBody) != "{}" {
		t.Fatalf("stored document = %+v, error = %v", got, err)
	}
	bad := &domains.Document{UserID: 1, Name: "bad grant", Mime: "application/json", JSONBody: []byte("{}"), Grant: []int{999}}
	if err := repo.CreateJSONDocument(ctx, bad); !errors.Is(err, apperrs.ErrRequestValidation) {
		t.Fatalf("invalid grant error = %v", err)
	}
	file := &domains.Document{UserID: 1, Name: "file", IsFile: true, IsPublic: true, Mime: "text/plain", Size: 3}
	if err := repo.CreateFileDocument(ctx, file); err != nil {
		t.Fatal(err)
	}
	checkList := func(viewer int, key, value string, count int) {
		t.Helper()
		list, err := repo.GetDocsList(ctx, viewer, 1, 10, key, value, key != "")
		if err != nil || len(list) != count {
			t.Fatalf("viewer %d filter %q got %+v, error = %v", viewer, key, list, err)
		}
		for _, entry := range list {
			if entry.ID == doc.ID && !slices.Equal(entry.LoginsGrant, []string{"guest"}) {
				t.Fatalf("unexpected grants %v", entry.LoginsGrant)
			}
		}
	}
	checkList(1, "", "", 1)
	checkList(2, "id", doc.ID.String(), 1)
	checkList(2, "created_at", doc.CreatedAt.Format(time.RFC3339Nano), 1)
	checkList(3, "", "", 0)
	status, etag := domains.DocumentStatusOK, "abc"
	if err := repo.UpdateDocumentEtagAndStatus(ctx, file.ID, &etag, &status); err != nil {
		t.Fatal(err)
	}
	checkList(3, "name", file.Name, 1)
	checkList(2, "", "", 2)
	status = domains.DocumentStatusDeleting
	if err := repo.UpdateDocumentEtagAndStatus(ctx, file.ID, nil, &status); err != nil {
		t.Fatal(err)
	}
	checkList(3, "", "", 0)
	if err := repo.DeleteDocumentByIDs(ctx, []uuid.UUID{file.ID}); err != nil {
		t.Fatal(err)
	}
	if err := goose.Down(db, migrations); err != nil {
		t.Fatal(err)
	}
	if err := goose.Up(db, migrations); err != nil {
		t.Fatal(err)
	}
}
