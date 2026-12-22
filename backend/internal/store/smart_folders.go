package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// SmartFolder is a saved search a user keeps in their folder list. Query uses the same grammar
// as DocFilter.Query.
type SmartFolder struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Query     string `json:"query"`
	Documents int    `json:"document_count"` // documents that match now; filled in by the API
}

// ValidateSearch reports why a query cannot be read. The document list treats a query it cannot
// parse as plain words, which suits typing; a query that is saved has to be well formed.
func ValidateSearch(q string) error {
	if !isStructuredSearch(q) {
		return nil
	}
	_, err := ParseSearchExpr(q)
	return err
}

// searchCondition turns a query into a WHERE condition on the document list, with the words to
// show excerpts for. It matches the same documents as DocFilter.Query. The condition is empty
// when the query does not narrow anything.
func searchCondition(q string) (cond string, args []any, terms string) {
	if isStructuredSearch(q) {
		if expr, err := ParseSearchExpr(q); err == nil && expr != nil {
			cond, args = expr.toSQL()
			return cond, args, positiveTerms(expr)
		}
	}
	if number, ok := documentNumber(q); ok {
		text := searchText{raw: fmt.Sprint(number)}
		cond, args = text.toSQL()
		return "(d.id = ? OR " + cond + ")", append([]any{number}, args...), text.raw
	}
	if FTSQuery(q) == "" {
		return "", nil, ""
	}
	cond, args = searchText{raw: q}.toSQL()
	return cond, args, q
}

// ListSmartFolders returns a user's smart folders by name, without document counts.
func (s *Store) ListSmartFolders(ctx context.Context, userID int64) ([]SmartFolder, error) {
	rows, err := s.q.QueryContext(ctx,
		`SELECT id, name, query FROM smart_folders WHERE user_id = ? ORDER BY name, id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list smart folders: %w", err)
	}
	defer rows.Close()
	var out []SmartFolder
	for rows.Next() {
		var f SmartFolder
		if err := rows.Scan(&f.ID, &f.Name, &f.Query); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// SmartFolderFor loads one of the user's smart folders. Another user's is ErrNotFound.
func (s *Store) SmartFolderFor(ctx context.Context, userID, id int64) (SmartFolder, error) {
	var f SmartFolder
	err := s.q.QueryRowContext(ctx,
		`SELECT id, name, query FROM smart_folders WHERE id = ? AND user_id = ?`, id, userID).
		Scan(&f.ID, &f.Name, &f.Query)
	if errors.Is(err, sql.ErrNoRows) {
		return SmartFolder{}, ErrNotFound
	}
	if err != nil {
		return SmartFolder{}, fmt.Errorf("load smart folder: %w", err)
	}
	return f, nil
}

// InsertSmartFolder saves a search. The caller has validated the name and query.
func (s *Store) InsertSmartFolder(ctx context.Context, userID int64, name, query string) (SmartFolder, error) {
	res, err := s.q.ExecContext(ctx,
		`INSERT INTO smart_folders (user_id, name, query) VALUES (?, ?, ?)`, userID, name, query)
	if err != nil {
		return SmartFolder{}, fmt.Errorf("insert smart folder: %w", mapErr(err))
	}
	id, err := res.LastInsertId()
	if err != nil {
		return SmartFolder{}, err
	}
	return SmartFolder{ID: id, Name: name, Query: query}, nil
}

// UpdateSmartFolder writes the name and query of one of the user's smart folders.
func (s *Store) UpdateSmartFolder(ctx context.Context, userID int64, f SmartFolder) error {
	res, err := s.q.ExecContext(ctx,
		`UPDATE smart_folders SET name = ?, query = ? WHERE id = ? AND user_id = ?`, f.Name, f.Query, f.ID, userID)
	if err != nil {
		return fmt.Errorf("update smart folder: %w", mapErr(err))
	}
	return requireRow(res)
}

// DeleteSmartFolder removes the saved search. No document is touched.
func (s *Store) DeleteSmartFolder(ctx context.Context, userID, id int64) error {
	res, err := s.q.ExecContext(ctx, `DELETE FROM smart_folders WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return fmt.Errorf("delete smart folder: %w", err)
	}
	return requireRow(res)
}

func requireRow(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
