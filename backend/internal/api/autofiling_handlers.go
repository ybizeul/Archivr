package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/archivr/backend/internal/archive"
	"github.com/archivr/backend/internal/autofiling"
	"github.com/archivr/backend/internal/store"
)

type autoFilingRuleView struct {
	Kind          string `json:"kind"`
	Query         string `json:"query"`
	FolderID      int64  `json:"folder_id,omitempty"`
	Correspondent string `json:"correspondent,omitempty"`
	TypeID        int64  `json:"type_id,omitempty"`
	Problem       string `json:"problem,omitempty"`
}

type autoFilingView struct {
	Rules []autoFilingRuleView `json:"rules"`
}

func (s *server) autoFilingView(r *http.Request, user store.User, cfg autofiling.Settings) autoFilingView {
	v := autoFilingView{Rules: make([]autoFilingRuleView, 0, len(cfg.Rules))}
	for _, rule := range cfg.Rules {
		item := autoFilingRuleView{
			Kind:          rule.Kind,
			Query:         rule.Query,
			FolderID:      rule.FolderID,
			Correspondent: rule.Correspondent,
			TypeID:        rule.TypeID,
		}
		switch rule.Kind {
		case autofiling.KindFolder:
			ok, err := s.Store.FolderVisibleTo(r.Context(), user.ID, rule.FolderID)
			if err != nil || !ok {
				item.Problem = "The destination folder no longer exists."
			} else if folder, err := s.Store.FolderByID(r.Context(), rule.FolderID); err != nil {
				item.Problem = "The destination folder no longer exists."
			} else if folder.ID == archive.InboxID {
				item.Problem = "Documents are already in the Inbox."
			} else if folder.IsSystem && strings.EqualFold(folder.Path, archive.TrashName) {
				item.Problem = "Documents cannot be auto-filed into Trash."
			} else if folder.Private || folder.PrivateInherited {
				item.Problem = "A private folder cannot be the destination."
			}
		case autofiling.KindType:
			if _, err := s.Store.TypeByID(r.Context(), rule.TypeID); err != nil {
				item.Problem = "The document type no longer exists."
			}
		}
		v.Rules = append(v.Rules, item)
	}
	return v
}

func (s *server) getAutoFiling(w http.ResponseWriter, r *http.Request, user store.User) {
	cfg, err := autofiling.LoadSettings(r.Context(), s.Store)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s.autoFilingView(r, user, cfg))
}

func (s *server) putAutoFiling(w http.ResponseWriter, r *http.Request, user store.User) {
	ctx := r.Context()
	var body autofiling.Settings
	if !decodeBody(w, r, &body) {
		return
	}
	cfg := body.Normalize()
	if err := cfg.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_SETTINGS", err.Error())
		return
	}
	for i, rule := range cfg.Rules {
		switch rule.Kind {
		case autofiling.KindFolder:
			if err := s.checkAutoFilingDestination(w, r, user, i+1, rule.FolderID); err != nil {
				return
			}
		case autofiling.KindType:
			if _, err := s.Store.TypeByID(ctx, rule.TypeID); err != nil {
				writeError(w, http.StatusBadRequest, "INVALID_SETTINGS", fmt.Sprintf("rule %d: the document type does not exist", i+1))
				return
			}
		}
	}
	if err := autofiling.SaveSettings(ctx, s.Store, cfg); err != nil {
		s.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s.autoFilingView(r, user, cfg))
}

func (s *server) checkAutoFilingDestination(w http.ResponseWriter, r *http.Request, user store.User, index int, folderID int64) error {
	bad := func(msg string) error {
		writeError(w, http.StatusBadRequest, "INVALID_SETTINGS", fmt.Sprintf("rule %d: %s", index, msg))
		return archive.ErrInvalid
	}
	if folderID == archive.InboxID {
		return bad("destination folder cannot be Inbox")
	}
	ok, err := s.Store.FolderVisibleTo(r.Context(), user.ID, folderID)
	if err != nil {
		s.writeStoreError(w, err)
		return err
	}
	if !ok {
		return bad("the destination folder does not exist")
	}
	folder, err := s.Store.FolderByID(r.Context(), folderID)
	if err != nil {
		s.writeStoreError(w, err)
		return err
	}
	switch {
	case folder.IsSystem && strings.EqualFold(folder.Path, archive.TrashName):
		return bad("documents cannot be auto-filed into Trash")
	case folder.Private || folder.PrivateInherited:
		return bad("a private folder cannot be the destination")
	}
	return nil
}
