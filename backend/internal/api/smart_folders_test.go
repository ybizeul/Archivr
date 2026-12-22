package api

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
)

type smartFolderJSON struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Query     string `json:"query"`
	Documents int    `json:"document_count"`
}

func (f *fixture) newSmartFolder(c *http.Cookie, name, query string) smartFolderJSON {
	f.t.Helper()
	rec := f.do(http.MethodPost, "/api/v1/smart-folders", map[string]any{"name": name, "query": query}, c)
	if rec.Code != http.StatusCreated {
		f.t.Fatalf("create smart folder %q: %d %s", query, rec.Code, rec.Body.String())
	}
	var out smartFolderJSON
	decodeInto(f.t, rec, &out)
	return out
}

func (f *fixture) smartFolders(c *http.Cookie) []smartFolderJSON {
	f.t.Helper()
	var list struct {
		Items []smartFolderJSON `json:"items"`
	}
	decodeInto(f.t, f.do(http.MethodGet, "/api/v1/smart-folders", nil, c), &list)
	return list.Items
}

// A smart folder lists exactly what typing its query in the search bar lists.
func TestSmartFolderMatchesSearch(t *testing.T) {
	f := newFixture(t)
	c := readerCookie(t, f)
	home := f.newFolder(c, "Home", 0)
	lease := f.uploadInto(c, home.ID, "lease", map[string]any{"title": "Lease café", "type": "Contract", "tags": []string{"flat"}, "document_date": "2025-03-01"})
	bill := f.uploadInto(c, home.ID, "bill", map[string]any{"title": "Power bill", "type": "Invoice", "tags": []string{"paid"}, "document_date": "2025-06-01"})
	f.uploadInto(c, home.ID, "other", map[string]any{"title": fmt.Sprintf("About %d", bill), "type": "Invoice"})

	queries := map[string]int{
		`lease`:                                1,
		`cafe`:                                 1,
		`"power bill"`:                         1,
		`nothinghere`:                          0,
		fmt.Sprint(bill):                       2,
		fmt.Sprintf("No. %d", bill):            2,
		`type:Invoice`:                         2,
		`type:Invoice NOT tag:paid`:            1,
		`(tag:flat OR tag:paid) AND date:2025`: 2,
		`type:Contract OR power`:               2,
	}
	for q, want := range queries {
		sf := f.newSmartFolder(c, q, q)
		got := f.docIDs(c, fmt.Sprintf("?smart=%d", sf.ID))
		searched := f.docIDs(c, "?q="+url.QueryEscape(q))
		slices.Sort(got)
		slices.Sort(searched)
		if !slices.Equal(got, searched) || len(got) != want || sf.Documents != want {
			t.Errorf("%q: smart %v, search %v, count %d, want %d", q, got, searched, sf.Documents, want)
		}
	}

	// A search inside a smart folder narrows it, for plain, numeric and structured queries.
	dated := f.newSmartFolder(c, "Dated", "date:2025")
	for q, want := range map[string]int64{"lease": lease, fmt.Sprint(bill): bill, "tag:paid": bill} {
		got := f.docIDs(c, fmt.Sprintf("?smart=%d&q=%s", dated.ID, url.QueryEscape(q)))
		if !slices.Equal(got, []int64{want}) {
			t.Errorf("search %q in smart folder = %v, want [%d]", q, got, want)
		}
	}

	// A document that goes to Trash leaves the smart folder and its count.
	if rec := f.do(http.MethodDelete, fmt.Sprintf("/api/v1/documents/%d", lease), nil, c); rec.Code != http.StatusNoContent {
		t.Fatalf("delete document: %d", rec.Code)
	}
	if got := f.docIDs(c, fmt.Sprintf("?smart=%d", dated.ID)); !slices.Equal(got, []int64{bill}) {
		t.Fatalf("after trash = %v, want [%d]", got, bill)
	}
	for _, sf := range f.smartFolders(c) {
		if sf.ID == dated.ID && sf.Documents != 1 {
			t.Fatalf("count after trash = %d, want 1", sf.Documents)
		}
	}
}

func TestSmartFolderShowsExcerpts(t *testing.T) {
	f := newFixture(t)
	c := readerCookie(t, f)
	home := f.newFolder(c, "Home", 0)
	f.uploadInto(c, home.ID, "lease", map[string]any{"title": "Lease renewal"})
	sf := f.newSmartFolder(c, "Leases", "lease NOT tag:old")
	rec := f.do(http.MethodGet, fmt.Sprintf("/api/v1/documents?smart=%d", sf.ID), nil, c)
	var list struct {
		Items []struct {
			Snippet string `json:"snippet"`
		} `json:"items"`
	}
	decodeInto(t, rec, &list)
	if len(list.Items) != 1 || !strings.Contains(list.Items[0].Snippet, "\x01") {
		t.Fatalf("items = %+v, want one with a highlighted excerpt", list.Items)
	}
}

func TestSmartFolderEditAndValidation(t *testing.T) {
	f := newFixture(t)
	c := readerCookie(t, f)
	sf := f.newSmartFolder(c, "  Bills ", " type:Invoice ")
	if sf.Name != "Bills" || sf.Query != "type:Invoice" {
		t.Fatalf("not trimmed: %+v", sf)
	}
	path := fmt.Sprintf("/api/v1/smart-folders/%d", sf.ID)

	for _, body := range []map[string]any{
		{"name": "x"},
		{"name": "", "query": "lease"},
		{"name": "x", "query": "  "},
		{"name": "x", "query": "(type:Invoice"},
		{"name": "x", "query": "lease OR"},
		{"name": "x", "query": "date:soon"},
		{"name": "x", "query": strings.Repeat("a", 1001)},
	} {
		if rec := f.do(http.MethodPost, "/api/v1/smart-folders", body, c); rec.Code != http.StatusBadRequest {
			t.Errorf("create %v: status %d, want 400", body, rec.Code)
		}
	}
	if rec := f.do(http.MethodPatch, path, map[string]any{"query": "NOT"}, c); rec.Code != http.StatusBadRequest {
		t.Errorf("patch with bad query: status %d, want 400", rec.Code)
	}
	if rec := f.do(http.MethodPost, "/api/v1/smart-folders", map[string]any{"name": "bills", "query": "x"}, c); rec.Code != http.StatusConflict {
		t.Errorf("same name: status %d, want 409", rec.Code)
	}

	var got smartFolderJSON
	decodeInto(t, f.do(http.MethodPatch, path, map[string]any{"query": "tag:paid"}, c), &got)
	if got.Name != "Bills" || got.Query != "tag:paid" {
		t.Fatalf("after patch: %+v", got)
	}
	if rec := f.do(http.MethodDelete, path, nil, c); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: status %d", rec.Code)
	}
	if list := f.smartFolders(c); len(list) != 0 {
		t.Fatalf("still listed: %+v", list)
	}
}

func TestSmartFoldersArePersonal(t *testing.T) {
	f := newFixture(t)
	reader := readerCookie(t, f)
	admin := adminCookie(t, f)

	secret := f.newFolder(admin, "Secret", 0)
	f.uploadInto(admin, secret.ID, "hidden", map[string]any{"title": "Lease hidden"})
	if rec := f.setPrivate(admin, secret.ID, true); rec.Code != http.StatusOK {
		t.Fatalf("make private: %d", rec.Code)
	}

	// Another user's private documents are neither listed nor counted.
	sf := f.newSmartFolder(reader, "Leases", "lease")
	if ids := f.docIDs(reader, fmt.Sprintf("?smart=%d", sf.ID)); len(ids) != 0 || sf.Documents != 0 {
		t.Fatalf("private document leaked: ids %v count %d", ids, sf.Documents)
	}
	// Each user has their own names.
	if own := f.newSmartFolder(admin, "Leases", "lease"); own.Documents != 1 {
		t.Fatalf("owner count = %d, want 1", own.Documents)
	}

	path := fmt.Sprintf("/api/v1/smart-folders/%d", sf.ID)
	for name, code := range map[string]int{
		"list":   f.do(http.MethodGet, fmt.Sprintf("/api/v1/documents?smart=%d", sf.ID), nil, admin).Code,
		"patch":  f.do(http.MethodPatch, path, map[string]any{"name": "Mine"}, admin).Code,
		"delete": f.do(http.MethodDelete, path, nil, admin).Code,
	} {
		if code != http.StatusNotFound {
			t.Errorf("%s another user's smart folder: status %d, want 404", name, code)
		}
	}
	if list := f.smartFolders(reader); len(list) != 1 || list[0].Name != "Leases" {
		t.Fatalf("reader's list = %+v", list)
	}
}
