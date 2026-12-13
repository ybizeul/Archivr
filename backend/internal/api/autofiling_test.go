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
	private := decodeFolder(t, f.do("POST", "/api/v1/folders", map[string]any{"name": "Secret"}, admin))
	if rec := f.setPrivate(admin, private, true); rec.Code != http.StatusOK {
		t.Fatalf("make private = %d", rec.Code)
	}
	var docType struct {
		ID int64 `json:"id"`
	}
	decodeInto(t, f.do("POST", "/api/v1/types", map[string]any{"name": "Invoice"}, admin), &docType)

	put := func(rules ...map[string]any) int {
		return f.do("PUT", "/api/v1/admin/settings/auto-filing", map[string]any{"rules": rules}, admin).Code
	}

	if code := put(
		map[string]any{"kind": "folder", "query": `(invoice and "electric company") or electricity`, "folder_id": bills},
		map[string]any{"kind": "correspondent", "query": `"electric company"`, "correspondent": "Electric Co"},
		map[string]any{"kind": "type", "query": `invoice`, "type_id": docType.ID},
	); code != http.StatusOK {
		t.Fatalf("save = %d", code)
	}

	decodeInto(t, f.do("GET", "/api/v1/admin/settings/auto-filing", nil, admin), &view)
	if len(view.Rules) != 3 ||
		view.Rules[0].Kind != "folder" || view.Rules[0].FolderID != bills ||
		view.Rules[1].Kind != "correspondent" || view.Rules[1].Correspondent != "Electric Co" ||
		view.Rules[2].Kind != "type" || view.Rules[2].TypeID != docType.ID {
		t.Fatalf("saved view = %+v", view)
	}
	for i, r := range view.Rules {
		if r.Problem != "" {
			t.Fatalf("rule %d unexpected problem: %q", i, r.Problem)
		}
	}

	bad := map[string][]map[string]any{
		"empty query":         {{"kind": "folder", "query": "  ", "folder_id": bills}},
		"invalid syntax":      {{"kind": "folder", "query": "(invoice and", "folder_id": bills}},
		"unknown kind":        {{"kind": "tag", "query": "invoice", "folder_id": bills}},
		"inbox folder":        {{"kind": "folder", "query": "invoice", "folder_id": 1}},
		"unknown folder":      {{"kind": "folder", "query": "invoice", "folder_id": 9999}},
		"private folder":      {{"kind": "folder", "query": "invoice", "folder_id": private}},
		"empty correspondent": {{"kind": "correspondent", "query": "invoice", "correspondent": "  "}},
		"unknown type":        {{"kind": "type", "query": "invoice", "type_id": 9999}},
	}
	for name, rules := range bad {
		rec := f.do("PUT", "/api/v1/admin/settings/auto-filing", map[string]any{"rules": rules}, admin)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s = %d %s", name, rec.Code, rec.Body.String())
		}
	}

	if code := put(); code != http.StatusOK {
		t.Fatalf("clear = %d", code)
	}
}
