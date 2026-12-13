package autofiling

import (
	"context"
	"fmt"
	"strings"

	"github.com/archivr/backend/internal/store"
)

const (
	settingsKey = "auto_filing"
	maxRules    = 200

	KindFolder        = "folder"
	KindCorrespondent = "correspondent"
	KindType          = "type"
)

// Rule maps a keyword expression to a folder, correspondent, or document type.
type Rule struct {
	Kind          string `json:"kind"` // "folder", "correspondent", or "type"
	Query         string `json:"query"`
	FolderID      int64  `json:"folder_id,omitempty"`
	Correspondent string `json:"correspondent,omitempty"`
	TypeID        int64  `json:"type_id,omitempty"`
}

// Settings holds the ordered list of auto-filing rules.
// Rules are evaluated in order; for each kind, the first match wins.
type Settings struct {
	Rules []Rule `json:"rules"`
}

// MatchResult holds the first matched value for each rule kind.
type MatchResult struct {
	FolderID      *int64
	Correspondent *string
	TypeID        *int64
}

// LoadSettings returns the saved auto-filing rules, or an empty list.
func LoadSettings(ctx context.Context, st *store.Store) (Settings, error) {
	var s Settings
	if _, err := st.GetJSON(ctx, settingsKey, &s); err != nil {
		return Settings{}, err
	}
	return s.Normalize(), nil
}

// SaveSettings stores s. Call Normalize and Validate first.
func SaveSettings(ctx context.Context, st *store.Store, s Settings) error {
	return st.PutJSON(ctx, settingsKey, s)
}

// Normalize trims strings, defaults missing kind to "folder", clears unused target fields,
// and ensures Rules is never nil.
func (s Settings) Normalize() Settings {
	out := make([]Rule, 0, len(s.Rules))
	for _, r := range s.Rules {
		kind := strings.ToLower(strings.TrimSpace(r.Kind))
		if kind == "" {
			kind = KindFolder
		}
		norm := Rule{
			Kind:  kind,
			Query: strings.TrimSpace(r.Query),
		}
		switch kind {
		case KindFolder:
			norm.FolderID = r.FolderID
		case KindCorrespondent:
			norm.Correspondent = strings.TrimSpace(r.Correspondent)
		case KindType:
			norm.TypeID = r.TypeID
		}
		out = append(out, norm)
	}
	s.Rules = out
	return s
}

// Validate checks rule count, kind, expression syntax, and target fields.
// Whether each folder or type exists and can be used is checked by the caller.
func (s Settings) Validate() error {
	if len(s.Rules) > maxRules {
		return fmt.Errorf("at most %d auto-filing rules are allowed", maxRules)
	}
	for i, r := range s.Rules {
		if _, err := Parse(r.Query); err != nil {
			return fmt.Errorf("rule %d: %w", i+1, err)
		}
		switch r.Kind {
		case KindFolder:
			if r.FolderID <= 0 {
				return fmt.Errorf("rule %d: destination folder is required", i+1)
			}
		case KindCorrespondent:
			if r.Correspondent == "" {
				return fmt.Errorf("rule %d: correspondent is required", i+1)
			}
			if len([]rune(r.Correspondent)) > 200 {
				return fmt.Errorf("rule %d: correspondent is too long", i+1)
			}
		case KindType:
			if r.TypeID <= 0 {
				return fmt.Errorf("rule %d: document type is required", i+1)
			}
		default:
			return fmt.Errorf("rule %d: unknown rule kind %q", i+1, r.Kind)
		}
	}
	return nil
}

// MatchAll evaluates rules in order against text and records the first match
// for each kind (folder, correspondent, type). Rules with invalid syntax are skipped.
func (s Settings) MatchAll(text string) MatchResult {
	var res MatchResult
	normalized := normalizeText(text)
	if normalized == "" {
		return res
	}
	for _, r := range s.Rules {
		switch r.Kind {
		case KindFolder:
			if res.FolderID != nil {
				continue
			}
		case KindCorrespondent:
			if res.Correspondent != nil {
				continue
			}
		case KindType:
			if res.TypeID != nil {
				continue
			}
		default:
			continue
		}
		expr, err := Parse(r.Query)
		if err != nil || !expr.eval(normalized) {
			continue
		}
		switch r.Kind {
		case KindFolder:
			id := r.FolderID
			res.FolderID = &id
		case KindCorrespondent:
			c := r.Correspondent
			res.Correspondent = &c
		case KindType:
			id := r.TypeID
			res.TypeID = &id
		}
		if res.FolderID != nil && res.Correspondent != nil && res.TypeID != nil {
			break
		}
	}
	return res
}
