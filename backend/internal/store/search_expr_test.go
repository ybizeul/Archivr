package store

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/archivr/backend/internal/db"
)

func TestParseSearchExpr(t *testing.T) {
	valid := []string{
		`type:Invoice`,
		`title:Invoice`,
		`title:"City Power" AND NOT title:draft`,
		`correspondent:"City Power" AND date:2025`,
		`(type:Invoice OR type:Receipt) AND NOT tag:paid`,
		`NOT ocr:failed AND (lease OR contract)`,
		`invoice OR receipt`,
		`type:Invoice NOT correspondent:Acme`,
		`date:2025-01..2025-06 AND "rent review"`,
		`date:>=2025-01-01 OR date:<=2020`,
	}
	for _, q := range valid {
		expr, err := ParseSearchExpr(q)
		if err != nil {
			t.Errorf("ParseSearchExpr(%q) error = %v", q, err)
			continue
		}
		if expr == nil {
			t.Errorf("ParseSearchExpr(%q) = nil", q)
			continue
		}
		sql, _ := expr.toSQL()
		if sql == "" {
			t.Errorf("ParseSearchExpr(%q).toSQL() is empty", q)
		}
	}

	invalid := []string{
		`(type:Invoice`,
		`type:Invoice)`,
		`AND type:Invoice`,
		`type:Invoice OR`,
		`NOT`,
		`type:`,
		`title:`,
		`date:notadate`,
		`"unclosed`,
	}
	for _, q := range invalid {
		if _, err := ParseSearchExpr(q); err == nil {
			t.Errorf("ParseSearchExpr(%q) expected error, got nil", q)
		}
	}
}

func TestTitleSearchCriterion(t *testing.T) {
	conn, err := db.Open(context.Background(), filepath.Join(t.TempDir(), "archivr.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	st := New(conn)
	ctx := context.Background()

	insertDoc := func(title, body, sha string) int64 {
		t.Helper()
		id, err := st.InsertDocumentRow(ctx, NewDocumentRow{
			Title:    title,
			FolderID: 1,
			Filename: sha + ".pdf",
			Mime:     "application/pdf",
			Size:     10,
			SHA256:   sha,
			Source:   "upload",
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := st.InTx(ctx, func(tx *Store) error {
			if err := tx.SaveOCRText(ctx, id, body, "tesseract", "eng"); err != nil {
				return err
			}
			return tx.SyncFTS(ctx, id)
		}); err != nil {
			t.Fatal(err)
		}
		return id
	}

	idTitleMatch := insertDoc("City Power Invoice", "monthly electricity statement", "sha1")
	idBodyOnly := insertDoc("Monthly Statement", "City Power invoice for March", "sha2")
	idPartialTitle := insertDoc("City Water Bill", "Power outage notice", "sha3")

	assertMatches := func(query string, wantIDs ...int64) {
		t.Helper()
		docs, total, err := st.ListDocuments(ctx, DocFilter{Query: query})
		if err != nil {
			t.Fatalf("ListDocuments(%q) error = %v", query, err)
		}
		if total != len(wantIDs) {
			t.Fatalf("ListDocuments(%q) total = %d, want %d (docs=%+v)", query, total, len(wantIDs), docs)
		}
		got := make(map[int64]bool, len(docs))
		for _, d := range docs {
			got[d.ID] = true
		}
		for _, id := range wantIDs {
			if !got[id] {
				t.Fatalf("ListDocuments(%q) missing doc %d, got %+v", query, id, got)
			}
		}
	}

	// title: matches only documents whose title matches.
	assertMatches(`title:invoice`, idTitleMatch)
	assertMatches(`title:"City Power"`, idTitleMatch)
	assertMatches(`NOT title:invoice`, idBodyOnly, idPartialTitle)

	// Plain text without a property still matches across all text properties (title + body).
	assertMatches(`invoice`, idTitleMatch, idBodyOnly)
	assertMatches(`"City Power"`, idTitleMatch, idBodyOnly, idPartialTitle)
}
