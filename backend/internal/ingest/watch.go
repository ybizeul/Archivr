package ingest

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/archivr/backend/internal/store"
)

const (
	importedDir = ".imported"
	rejectedDir = ".rejected"
	// settle is how long a file must stay unchanged before it is read.
	// Copies into the folder are still in progress until then.
	settle = 2 * time.Second
)

type fileSig struct {
	size int64
	mod  time.Time
}

// errIncomplete means a settled file is a PDF cut short. It stays in place.
var errIncomplete = errors.New("incomplete file")

// Watcher imports files dropped into a folder.
//
// A file is imported only after two scans see the same size and modification
// time, and it is at least settle old. A partly copied file is never read.
// Imported files move to .imported/, unsupported ones to .rejected/, and both
// are kept so nothing is lost. Errors leave the file in place to retry.
//
// A PDF with no end-of-file marker is held in place, not imported and not moved.
// It is read again only once its size or modification time changes, so a copy
// that is still being written is picked up whole when it finishes.
type Watcher struct {
	Importer *Importer
	Dir      string
	// FolderID is the Archivr folder files are put into. Zero means INBOX. If that folder is
	// gone, files go to INBOX instead, so nothing waits in the watch folder.
	FolderID int64
	Interval time.Duration
	Settle   time.Duration // zero means the default
	Log      *slog.Logger

	prev map[string]fileSig
	held map[string]fileSig // files judged incomplete, by the signature they had then
}

// Run scans until ctx is cancelled.
func (w *Watcher) Run(ctx context.Context) {
	if w.Interval <= 0 {
		w.Interval = 5 * time.Second
	}
	ticker := time.NewTicker(w.Interval)
	defer ticker.Stop()
	for {
		if err := w.Scan(ctx); err != nil && ctx.Err() == nil {
			w.logger().Error("watch folder scan failed", "dir", w.Dir, "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (w *Watcher) logger() *slog.Logger {
	if w.Log != nil {
		return w.Log
	}
	return slog.Default()
}

func (w *Watcher) settleFor() time.Duration {
	if w.Settle > 0 {
		return w.Settle
	}
	return settle
}

// Scan runs one pass over the folder and returns how many files were handled.
func (w *Watcher) Scan(ctx context.Context) error {
	for _, sub := range []string{importedDir, rejectedDir} {
		if err := os.MkdirAll(filepath.Join(w.Dir, sub), 0o755); err != nil {
			return err
		}
	}
	entries, err := os.ReadDir(w.Dir)
	if err != nil {
		return fmt.Errorf("read watch folder: %w", err)
	}

	current := map[string]fileSig{}
	moved := map[string]bool{}
	for _, e := range entries {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		name := e.Name()
		if e.IsDir() || strings.HasPrefix(name, ".") {
			continue
		}
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		sig := fileSig{size: info.Size(), mod: info.ModTime()}
		current[name] = sig

		prev, seen := w.prev[name]
		if !seen || prev != sig || time.Since(sig.mod) < w.settleFor() {
			continue // still changing, or too new to trust
		}
		if heldSig, ok := w.held[name]; ok && heldSig == sig {
			continue // already judged incomplete, and it has not changed since
		}
		done, err := w.handle(ctx, name, info.ModTime())
		if errors.Is(err, errIncomplete) {
			w.logger().Warn("watch holding incomplete PDF until it changes", "file", name, "reason", err)
			if w.held == nil {
				w.held = map[string]fileSig{}
			}
			w.held[name] = sig
			continue
		}
		if err != nil {
			w.logger().Error("watch import failed, will retry", "file", name, "error", err)
			continue
		}
		if done {
			moved[name] = true
		}
	}
	w.prev = map[string]fileSig{}
	for name, sig := range current {
		if !moved[name] {
			w.prev[name] = sig
		}
	}
	for name := range w.held {
		if _, ok := current[name]; !ok {
			delete(w.held, name) // gone from the folder
		}
	}
	return nil
}

// handle imports one settled file and moves it aside. It reports whether the file was moved.
func (w *Watcher) handle(ctx context.Context, name string, mod time.Time) (bool, error) {
	path := filepath.Join(w.Dir, name)
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	if reason := IncompletePDF(data); reason != "" {
		return false, fmt.Errorf("%w: %s", errIncomplete, reason)
	}
	date := mod.Local().Format("2006-01-02")
	folderID, err := w.destination(ctx)
	if err != nil {
		return false, err
	}
	res, err := w.Importer.Import(ctx, Candidate{
		Source:       "watch",
		SourceRef:    fmt.Sprintf("%s|%d", name, len(data)),
		Filename:     name,
		DocumentDate: &date,
		FolderID:     folderID,
		Data:         data,
	})
	if err != nil {
		return false, err
	}

	switch res.Status {
	case Imported:
		w.logger().Info("watch imported", "file", name, "document", res.Document.ID)
		return true, moveAside(path, filepath.Join(w.Dir, importedDir, name))
	case Duplicate:
		w.logger().Info("watch duplicate, already filed", "file", name, "document", res.Document.ID)
		return true, moveAside(path, filepath.Join(w.Dir, importedDir, name))
	case AlreadyImported:
		// An earlier pass imported it but could not move it. Finish the move now.
		return true, moveAside(path, filepath.Join(w.Dir, importedDir, name))
	default:
		w.logger().Warn("watch rejected file", "file", name, "reason", res.Reason)
		return true, moveAside(path, filepath.Join(w.Dir, rejectedDir, name))
	}
}

// moveAside renames a file into a sub-folder, adding a counter if the name is taken.
func moveAside(from, to string) error {
	target := to
	ext := filepath.Ext(to)
	stem := strings.TrimSuffix(to, ext)
	for i := 2; ; i++ {
		if _, err := os.Lstat(target); os.IsNotExist(err) {
			break
		}
		target = fmt.Sprintf("%s (%d)%s", stem, i, ext)
	}
	return os.Rename(from, target)
}

// destination returns the folder to file into: the configured one while it can be used,
// otherwise INBOX (0).
func (w *Watcher) destination(ctx context.Context) (int64, error) {
	if w.FolderID <= 0 || w.Importer == nil || w.Importer.Store == nil {
		return 0, nil
	}
	f, err := w.Importer.Store.FolderByID(ctx, w.FolderID)
	if errors.Is(err, store.ErrNotFound) {
		w.logger().Warn("watch destination folder is gone, filing into INBOX", "dir", w.Dir, "folder", w.FolderID)
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	// Trash and private folders are not valid destinations. Documents filed there by a
	// watcher would vanish or belong to nobody.
	if (f.IsSystem && strings.EqualFold(f.Path, "trash")) || f.Private || f.PrivateInherited {
		w.logger().Warn("watch destination folder cannot be used, filing into INBOX", "dir", w.Dir, "folder", w.FolderID)
		return 0, nil
	}
	return w.FolderID, nil
}
