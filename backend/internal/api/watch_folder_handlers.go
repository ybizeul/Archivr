package api

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/archivr/backend/internal/archive"
	"github.com/archivr/backend/internal/ingest"
	"github.com/archivr/backend/internal/store"
)

// watchFolderView is one extra watch folder, with whether the server can use it right now.
type watchFolderView struct {
	Path     string `json:"path"`
	FolderID int64  `json:"folder_id"`
	// Problem says why the folder cannot be watched, such as a path that is missing. Empty when fine.
	Problem string `json:"problem"`
}

type watchFoldersView struct {
	// MainPath is the folder set with WATCH_DIR. It always files into INBOX and cannot be removed.
	MainPath string            `json:"main_path"`
	Folders  []watchFolderView `json:"folders"`
}

func (s *server) watchFoldersView(cfg ingest.WatchFolders) watchFoldersView {
	v := watchFoldersView{MainPath: s.WatchDir, Folders: make([]watchFolderView, 0, len(cfg.Folders))}
	for _, f := range cfg.Folders {
		item := watchFolderView{Path: f.Path, FolderID: f.FolderID}
		info, err := os.Stat(f.Path)
		switch {
		case err != nil:
			item.Problem = "This folder does not exist or cannot be read."
		case !info.IsDir():
			item.Problem = "This path is not a folder."
		}
		v.Folders = append(v.Folders, item)
	}
	return v
}

func (s *server) getWatchFolders(w http.ResponseWriter, r *http.Request, _ store.User) {
	cfg, err := ingest.LoadWatchFolders(r.Context(), s.Store)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s.watchFoldersView(cfg))
}

// putWatchFolders replaces the list of extra watch folders. The main watch folder is not in
// the list and cannot be changed here.
func (s *server) putWatchFolders(w http.ResponseWriter, r *http.Request, user store.User) {
	ctx := r.Context()
	var body ingest.WatchFolders
	if !decodeBody(w, r, &body) {
		return
	}
	cfg := body.Normalize()
	reserved := []string{s.Archive.Layout.DocumentsRoot(), s.Archive.Layout.TrashDir(), s.Archive.Layout.CacheDir()}
	if err := cfg.Validate(s.WatchDir, reserved...); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_SETTINGS", err.Error())
		return
	}
	for _, f := range cfg.Folders {
		info, err := os.Stat(f.Path)
		if err != nil || !info.IsDir() {
			writeError(w, http.StatusBadRequest, "INVALID_SETTINGS", fmt.Sprintf("%s is not a folder on this server", f.Path))
			return
		}
		if err := s.checkDestination(w, r, user, f); err != nil {
			return
		}
	}
	if err := ingest.SaveWatchFolders(ctx, s.Store, cfg); err != nil {
		s.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s.watchFoldersView(cfg))
}

// checkDestination writes the error answer and returns an error when files cannot be filed
// into the destination folder: it is missing, hidden from this admin, private, or Trash.
func (s *server) checkDestination(w http.ResponseWriter, r *http.Request, user store.User, f ingest.WatchFolder) error {
	bad := func(msg string) error {
		writeError(w, http.StatusBadRequest, "INVALID_SETTINGS", fmt.Sprintf("%s: %s", f.Path, msg))
		return archive.ErrInvalid
	}
	ok, err := s.Store.FolderVisibleTo(r.Context(), user.ID, f.FolderID)
	if err != nil {
		s.writeStoreError(w, err)
		return err
	}
	if !ok {
		return bad("the destination folder does not exist")
	}
	folder, err := s.Store.FolderByID(r.Context(), f.FolderID)
	if err != nil {
		s.writeStoreError(w, err)
		return err
	}
	switch {
	case folder.IsSystem && strings.EqualFold(folder.Path, "trash"):
		return bad("documents cannot be filed into Trash")
	case folder.Private || folder.PrivateInherited:
		return bad("a private folder cannot be the destination, because it would be private to one person")
	}
	return nil
}
