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
)

// Rule maps a keyword expression to a destination folder.
type Rule struct {
	Query    string `json:"query"`
	FolderID int64  `json:"folder_id"`
}

// Settings holds the ordered list of auto-filing rules.
// Rules are evaluated in order; the first match wins.
type Settings struct {
	Rules []Rule `json:"rules"`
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

// Normalize trims queries and ensures Rules is never nil.
func (s Settings) Normalize() Settings {
	out := make([]Rule, 0, len(s.Rules))
	for _, r := range s.Rules {
		out = append(out, Rule{
			Query:    strings.TrimSpace(r.Query),
			FolderID: r.FolderID,
		})
	}
	s.Rules = out
	return s
}

// Validate checks rule count, expression syntax, and that every rule names a folder.
// Whether each folder exists and can be filed into is checked by the caller.
func (s Settings) Validate() error {
	if len(s.Rules) > maxRules {
		return fmt.Errorf("at most %d auto-filing rules are allowed", maxRules)
	}
	for i, r := range s.Rules {
		if _, err := Parse(r.Query); err != nil {
			return fmt.Errorf("rule %d: %w", i+1, err)
		}
		if r.FolderID <= 0 {
			return fmt.Errorf("rule %d: destination folder is required", i+1)
		}
	}
	return nil
}

// Match evaluates the rules in order against text and returns the FolderID of
// the first matching rule. Rules with invalid syntax are skipped.
func (s Settings) Match(text string) (int64, bool) {
	normalized := normalizeText(text)
	if normalized == "" {
		return 0, false
	}
	for _, r := range s.Rules {
		expr, err := Parse(r.Query)
		if err != nil {
			continue
		}
		if expr.eval(normalized) {
			return r.FolderID, true
		}
	}
	return 0, false
}
