package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWatchFoldersEndpoints(t *testing.T) {
	f := newFixture(t)
	admin := adminCookie(t, f)

	for _, method := range []string{"GET", "PUT"} {
		if rec := f.do(method, "/api/v1/admin/settings/watch-folders", nil, readerCookie(t, f)); rec.Code != http.StatusForbidden {
			t.Errorf("%s as user = %d, want 403", method, rec.Code)
		}
		if rec := f.do(method, "/api/v1/admin/settings/watch-folders", nil); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s signed out = %d, want 401", method, rec.Code)
		}
	}

	var view watchFoldersView
	decodeInto(t, f.do("GET", "/api/v1/admin/settings/watch-folders", nil, admin), &view)
	if view.MainPath == "" || view.Folders == nil || len(view.Folders) != 0 {
		t.Fatalf("initial view = %+v", view)
	}

	dest := decodeFolder(t, f.do("POST", "/api/v1/folders", map[string]any{"name": "Bills"}, admin))
	private := decodeFolder(t, f.do("POST", "/api/v1/folders", map[string]any{"name": "Secret"}, admin))
	if rec := f.setPrivate(admin, private, true); rec.Code != http.StatusOK {
		t.Fatalf("make private = %d", rec.Code)
	}
	dir := t.TempDir()
	put := func(folders ...map[string]any) int {
		return f.do("PUT", "/api/v1/admin/settings/watch-folders", map[string]any{"folders": folders}, admin).Code
	}

	if code := put(map[string]any{"path": dir, "folder_id": dest}); code != http.StatusOK {
		t.Fatalf("save = %d", code)
	}
	decodeInto(t, f.do("GET", "/api/v1/admin/settings/watch-folders", nil, admin), &view)
	if len(view.Folders) != 1 || view.Folders[0].FolderID != dest || view.Folders[0].Problem != "" {
		t.Fatalf("saved view = %+v", view)
	}

	// A missing destination means INBOX.
	if code := put(map[string]any{"path": dir}); code != http.StatusOK {
		t.Fatalf("save without destination = %d", code)
	}
	decodeInto(t, f.do("GET", "/api/v1/admin/settings/watch-folders", nil, admin), &view)
	if view.Folders[0].FolderID != 1 {
		t.Fatalf("default destination = %d, want INBOX", view.Folders[0].FolderID)
	}

	bad := map[string][]map[string]any{
		"relative path":   {{"path": "scans", "folder_id": dest}},
		"missing path":    {{"path": filepath.Join(dir, "nope"), "folder_id": dest}},
		"main folder":     {{"path": f.watchDir(), "folder_id": dest}},
		"archive storage": {{"path": filepath.Join(filepath.Dir(f.watchDir()), "documents"), "folder_id": dest}},
		"duplicate":       {{"path": dir, "folder_id": dest}, {"path": dir + "/", "folder_id": 1}},
		"unknown folder":  {{"path": dir, "folder_id": 9999}},
		"private folder":  {{"path": dir, "folder_id": private}},
		"empty path":      {{"path": "  ", "folder_id": dest}},
	}
	for name, folders := range bad {
		if name == "archive storage" || name == "main folder" {
			if err := os.MkdirAll(folders[0]["path"].(string), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		rec := f.do("PUT", "/api/v1/admin/settings/watch-folders", map[string]any{"folders": folders}, admin)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s = %d %s", name, rec.Code, rec.Body.String())
		}
	}
	// A rejected save leaves the old list alone.
	decodeInto(t, f.do("GET", "/api/v1/admin/settings/watch-folders", nil, admin), &view)
	if len(view.Folders) != 1 || !strings.HasPrefix(view.Folders[0].Path, dir) {
		t.Fatalf("list changed by a rejected save: %+v", view)
	}

	if code := put(); code != http.StatusOK {
		t.Fatalf("clear = %d", code)
	}
}

func (f *fixture) watchDir() string {
	var v watchFoldersView
	decodeInto(f.t, f.do("GET", "/api/v1/admin/settings/watch-folders", nil, adminCookie(f.t, f)), &v)
	return v.MainPath
}
