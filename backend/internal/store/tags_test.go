package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/archivr/backend/internal/db"
)

func TestOrphanedTagsAreDeleted(t *testing.T) {
	conn, err := db.Open(context.Background(), filepath.Join(t.TempDir(), "archivr.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	st := New(conn)
	ctx := context.Background()

	insertDoc := func(name string) int64 {
		t.Helper()
		res, err := conn.ExecContext(ctx, `
			INSERT INTO documents (title, folder_id, filename, mime, size, sha256, source)
			VALUES (?, 1, ?, 'application/pdf', 1, ?, 'upload')`, name, name+".pdf", "sha-"+name)
		if err != nil {
			t.Fatal(err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}

	doc1 := insertDoc("doc1")
	doc2 := insertDoc("doc2")

	if err := st.SetDocumentTags(ctx, doc1, []string{"shared", "only-doc1"}); err != nil {
		t.Fatal(err)
	}
	if err := st.SetDocumentTags(ctx, doc2, []string{"shared", "only-doc2"}); err != nil {
		t.Fatal(err)
	}

	tags, err := st.ListTags(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 3 {
		t.Fatalf("got %d tags, want 3: %+v", len(tags), tags)
	}
	sharedID := int64(0)
	onlyDoc1ID := int64(0)
	for _, tg := range tags {
		switch tg.Name {
		case "shared":
			sharedID = tg.ID
		case "only-doc1":
			onlyDoc1ID = tg.ID
		}
	}

	// Removing "only-doc1" from doc1 deletes the orphaned tag, while keeping "shared" with its original ID.
	if err := st.SetDocumentTags(ctx, doc1, []string{"shared"}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.TagByID(ctx, onlyDoc1ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("TagByID(only-doc1) = %v, want ErrNotFound", err)
	}
	sharedTag, err := st.TagByID(ctx, sharedID)
	if err != nil {
		t.Fatalf("TagByID(shared) = %v, want nil", err)
	}
	if sharedTag.Documents != 2 {
		t.Fatalf("shared document_count = %d, want 2", sharedTag.Documents)
	}

	// Clearing all tags on doc1 keeps "shared" because doc2 still carries it.
	if err := st.SetDocumentTags(ctx, doc1, nil); err != nil {
		t.Fatal(err)
	}
	if sharedTag, err = st.TagByID(ctx, sharedID); err != nil || sharedTag.Documents != 1 {
		t.Fatalf("after clearing doc1, shared = %+v, err = %v", sharedTag, err)
	}

	// Deleting doc2 removes both "shared" and "only-doc2" because no document carries them anymore.
	if err := st.DeleteDocumentRow(ctx, doc2); err != nil {
		t.Fatal(err)
	}
	tags, err = st.ListTags(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 0 {
		t.Fatalf("after deleting doc2, ListTags = %+v, want empty", tags)
	}
	var count int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM tags`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("tags table has %d rows, want 0", count)
	}
}
