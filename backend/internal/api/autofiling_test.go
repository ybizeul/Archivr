package api

import (
	"net/http"
	"testing"
)

func TestAutoFilingEndpoints(t *testing.T) {
	f := newFixture(t)
	admin := adminCookie(t, f)

	for _, method := range []string{"GET", "PUT"} {
		if rec := f.do(method, "/api/v1/admin/settings/auto-filing", nil, readerCookie(t, f)); rec.Code != http.StatusForbidden {
			t.Errorf("%s as user = %d, want 403", method, rec.Code)
		}
		if rec := f.do(method, "/api/v1/admin/settings/auto-filing", nil); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s signed out = %d, want 401", method, rec.Code)
		}
	}

	var view autoFilingView
	decodeInto(t, f.do("GET", "/api/v1/admin/settings/auto-filing", nil, admin), &view)
	if view.Rules == nil || len(view.Rules) != 0 {
		t.Fatalf("initial view = %+v", view)
	}

	bills := decodeFolder(t, f.do("POST", "/api/v1/folders", map[string]any{"name": "Bills"}, admin))
	taxes := decodeFolder(t, f.do("POST", "/api/v1/folders", map[string]any{"name": "Taxes"}, admin))
	private := decodeFolder(t, f.do("POST", "/api/v1/folders", map[string]any{"name": "Secret"}, admin))
	if rec := f.setPrivate(admin, private, true); rec.Code != http.StatusOK {
		t.Fatalf("make private = %d", rec.Code)
	}

	put := func(rules ...map[string]any) int {
		return f.do("PUT", "/api/v1/admin/settings/auto-filing", map[string]any{"rules": rules}, admin).Code
	}

	if code := put(
		map[string]any{"query": `(invoice and "electric company") or electricity`, "folder_id": bills},
		map[string]any{"query": `tax and "2026"`, "folder_id": taxes},
	); code != http.StatusOK {
		t.Fatalf("save = %d", code)
	}

	decodeInto(t, f.do("GET", "/api/v1/admin/settings/auto-filing", nil, admin), &view)
	if len(view.Rules) != 2 || view.Rules[0].FolderID != bills || view.Rules[1].FolderID != taxes {
		t.Fatalf("saved view = %+v", view)
	}
	if view.Rules[0].Problem != "" || view.Rules[1].Problem != "" {
		t.Fatalf("unexpected problem = %+v", view.Rules)
	}

	bad := map[string][]map[string]any{
		"empty query":    {{"query": "  ", "folder_id": bills}},
		"invalid syntax": {{"query": "(invoice and", "folder_id": bills}},
		"inbox folder":   {{"query": "invoice", "folder_id": 1}},
		"unknown folder": {{"query": "invoice", "folder_id": 9999}},
		"private folder": {{"query": "invoice", "folder_id": private}},
	}
	for name, rules := range bad {
		rec := f.do("PUT", "/api/v1/admin/settings/auto-filing", map[string]any{"rules": rules}, admin)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s = %d %s", name, rec.Code, rec.Body.String())
		}
	}

	// Clearing rules succeeds.
	if code := put(); code != http.StatusOK {
		t.Fatalf("clear = %d", code)
	}
}
