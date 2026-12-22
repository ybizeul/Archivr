package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/archivr/backend/internal/archive"
	"github.com/archivr/backend/internal/store"
)

const (
	maxSmartFolderNameLen  = 100
	maxSmartFolderQueryLen = 1000
)

type smartFolderBody struct {
	Name  *string `json:"name"`
	Query *string `json:"query"`
}

// apply puts the fields that were sent on f and returns why the result cannot be saved, or "".
func (b smartFolderBody) apply(f *store.SmartFolder) string {
	if b.Name != nil {
		f.Name = strings.TrimSpace(*b.Name)
	}
	if b.Query != nil {
		f.Query = strings.TrimSpace(*b.Query)
	}
	if f.Name == "" || utf8.RuneCountInString(f.Name) > maxSmartFolderNameLen {
		return "name must be 1 to 100 characters"
	}
	if f.Query == "" || utf8.RuneCountInString(f.Query) > maxSmartFolderQueryLen {
		return "query must be 1 to 1000 characters"
	}
	if err := store.ValidateSearch(f.Query); err != nil {
		return "query: " + err.Error()
	}
	return ""
}

// excludeTrash leaves documents in Trash out of a listing that is not limited to a folder.
func (s *server) excludeTrash(ctx context.Context, f *store.DocFilter) error {
	if f.FolderID != 0 {
		return nil
	}
	trash, err := s.Store.FolderByPath(ctx, archive.TrashName)
	if errors.Is(err, store.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	f.ExcludeFolderID = trash.ID
	return nil
}

// countSmartFolders sets how many documents the user would see in each smart folder.
func (s *server) countSmartFolders(ctx context.Context, user store.User, folders []store.SmartFolder) error {
	if len(folders) == 0 {
		return nil
	}
	f := store.DocFilter{ViewerID: user.ID, CountOnly: true}
	if err := s.excludeTrash(ctx, &f); err != nil {
		return err
	}
	for i := range folders {
		f.SmartQuery = folders[i].Query
		_, total, err := s.Store.ListDocuments(ctx, f)
		if err != nil {
			return err
		}
		folders[i].Documents = total
	}
	return nil
}

func (s *server) writeSmartFolder(w http.ResponseWriter, r *http.Request, user store.User, status int, f store.SmartFolder) {
	one := []store.SmartFolder{f}
	if err := s.countSmartFolders(r.Context(), user, one); err != nil {
		s.writeStoreError(w, err)
		return
	}
	writeJSON(w, status, one[0])
}

func (s *server) listSmartFolders(w http.ResponseWriter, r *http.Request, user store.User) {
	folders, err := s.Store.ListSmartFolders(r.Context(), user.ID)
	if err == nil {
		err = s.countSmartFolders(r.Context(), user, folders)
	}
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": nonNil(folders)})
}

func (s *server) createSmartFolder(w http.ResponseWriter, r *http.Request, user store.User) {
	var body smartFolderBody
	if !decodeBody(w, r, &body) {
		return
	}
	var f store.SmartFolder
	if problem := body.apply(&f); problem != "" {
		writeError(w, http.StatusBadRequest, "INVALID", problem)
		return
	}
	f, err := s.Store.InsertSmartFolder(r.Context(), user.ID, f.Name, f.Query)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	s.writeSmartFolder(w, r, user, http.StatusCreated, f)
}

func (s *server) patchSmartFolder(w http.ResponseWriter, r *http.Request, user store.User) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var body smartFolderBody
	if !decodeBody(w, r, &body) {
		return
	}
	f, err := s.Store.SmartFolderFor(r.Context(), user.ID, id)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	if problem := body.apply(&f); problem != "" {
		writeError(w, http.StatusBadRequest, "INVALID", problem)
		return
	}
	if err := s.Store.UpdateSmartFolder(r.Context(), user.ID, f); err != nil {
		s.writeStoreError(w, err)
		return
	}
	s.writeSmartFolder(w, r, user, http.StatusOK, f)
}

func (s *server) deleteSmartFolder(w http.ResponseWriter, r *http.Request, user store.User) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.Store.DeleteSmartFolder(r.Context(), user.ID, id); err != nil {
		s.writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
