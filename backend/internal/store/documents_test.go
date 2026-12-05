package store

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/archivr/backend/internal/db"
)

func TestListDocumentsPrefersDocumentDate(t *testing.T) {
	conn, err := db.Open(context.Background(), filepath.Join(t.TempDir(), "archivr.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	st := New(conn)
	ctx := context.Background()
	if _, err := conn.ExecContext(ctx, `
		INSERT INTO documents (title, document_date, created_at, folder_id, filename, mime, size, sha256, source)
		VALUES
			('Old paper, filed today', '2020-01-15', '2026-12-01T10:00:00.000Z', 1, 'a.pdf', 'application/pdf', 1, 'a', 'upload'),
			('No date, filed last year', NULL, '2025-06-01T10:00:00.000Z', 1, 'b.pdf', 'application/pdf', 1, 'b', 'upload'),
			('Recent paper, filed long ago', '2026-03-01', '2024-01-01T10:00:00.000Z', 1, 'c.pdf', 'application/pdf', 1, 'c', 'upload'),
			('Same day, filed later', '2020-01-15', '2026-12-01T18:00:00.000Z', 1, 'd.pdf', 'application/pdf', 1, 'd', 'upload')`); err != nil {
		t.Fatal(err)
	}

	newest := []string{
		"Recent paper, filed long ago",
		"No date, filed last year",
		"Same day, filed later",
		"Old paper, filed today",
	}
	for _, sort := range []string{"", "newest"} {
		docs, total, err := st.ListDocuments(ctx, DocFilter{Limit: 10, Sort: sort})
		if err != nil || total != len(newest) {
			t.Fatalf("sort %q: total=%d err=%v", sort, total, err)
		}
		for i, title := range newest {
			if docs[i].Title != title {
				t.Errorf("sort %q position %d = %q, want %q", sort, i, docs[i].Title, title)
			}
		}
	}

	docs, _, err := st.ListDocuments(ctx, DocFilter{Limit: 10, Sort: "oldest"})
	if err != nil {
		t.Fatal(err)
	}
	for i := range newest {
		want := newest[len(newest)-1-i]
		if docs[i].Title != want {
			t.Errorf("oldest position %d = %q, want %q", i, docs[i].Title, want)
		}
	}

	// The document-date sort keeps undated documents last, after every dated one.
	docs, _, err = st.ListDocuments(ctx, DocFilter{Limit: 10, Sort: "date"})
	if err != nil {
		t.Fatal(err)
	}
	dated := []string{"Recent paper, filed long ago", "Same day, filed later", "Old paper, filed today", "No date, filed last year"}
	for i, title := range dated {
		if docs[i].Title != title {
			t.Errorf("date position %d = %q, want %q", i, docs[i].Title, title)
		}
	}
}
