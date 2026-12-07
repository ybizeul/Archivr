package ingest

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/archivr/backend/internal/store"
)

const (
	watchFoldersKey  = "watch_folders"
	maxWatchFolders  = 50
	reloadWatchEvery = 10 * time.Second
)

// WatchFolder is an extra folder on the server's file system that is watched like the
// main watch folder. What it brings in is filed into FolderID instead of INBOX.
type WatchFolder struct {
	Path     string `json:"path"`
	FolderID int64  `json:"folder_id"` // destination folder in Archivr; 0 means INBOX
}

// WatchFolders is the list of extra watch folders. The main one, set with WATCH_DIR,
// always exists, always files into INBOX, and is not part of this list.
type WatchFolders struct {
	Folders []WatchFolder `json:"folders"`
}

// LoadWatchFolders returns the saved extra watch folders, or an empty list.
func LoadWatchFolders(ctx context.Context, st *store.Store) (WatchFolders, error) {
	var w WatchFolders
	if _, err := st.GetJSON(ctx, watchFoldersKey, &w); err != nil {
		return WatchFolders{}, err
	}
	return w.Normalize(), nil
}

// SaveWatchFolders stores w. Call Normalize and Validate first.
func SaveWatchFolders(ctx context.Context, st *store.Store, w WatchFolders) error {
	return st.PutJSON(ctx, watchFoldersKey, w)
}

// Normalize cleans each path, turns a missing destination into INBOX, and never leaves
// the list nil.
func (w WatchFolders) Normalize() WatchFolders {
	out := make([]WatchFolder, 0, len(w.Folders))
	for _, f := range w.Folders {
		p := strings.TrimSpace(f.Path)
		if p != "" {
			p = filepath.Clean(p)
		}
		if f.FolderID <= 0 {
			f.FolderID = 1 // INBOX
		}
		out = append(out, WatchFolder{Path: p, FolderID: f.FolderID})
	}
	w.Folders = out
	return w
}

// Validate checks the list by itself. The main watch folder and the reserved folders are
// off limits: a watched folder is emptied of files, so it must not hold the archive. Whether
// each path exists, and whether each destination can be filed into, is checked by the caller.
func (w WatchFolders) Validate(mainDir string, reserved ...string) error {
	if len(w.Folders) > maxWatchFolders {
		return fmt.Errorf("at most %d extra watch folders are allowed", maxWatchFolders)
	}
	seen := map[string]bool{}
	for i, f := range w.Folders {
		switch {
		case f.Path == "":
			return fmt.Errorf("watch folder %d has no path", i+1)
		case !filepath.IsAbs(f.Path):
			return fmt.Errorf("%s: the path must be absolute", f.Path)
		case strings.ContainsRune(f.Path, 0):
			return fmt.Errorf("watch folder %d: the path is not valid", i+1)
		}
		if mainDir != "" && samePath(f.Path, mainDir) {
			return fmt.Errorf("%s is already the main watch folder", f.Path)
		}
		for _, r := range reserved {
			if r != "" && (within(f.Path, r) || within(r, f.Path)) {
				return fmt.Errorf("%s overlaps the archive's own storage and cannot be watched", f.Path)
			}
		}
		key := filepath.Clean(f.Path)
		if seen[key] {
			return fmt.Errorf("%s is listed more than once", f.Path)
		}
		seen[key] = true
	}
	return nil
}

func samePath(a, b string) bool { return filepath.Clean(a) == filepath.Clean(b) }

// within reports whether path is dir itself or lies inside it.
func within(path, dir string) bool {
	rel, err := filepath.Rel(filepath.Clean(dir), filepath.Clean(path))
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

// WatchManager runs the main watch folder, which files into INBOX, and one watcher for each
// extra folder in the settings. It reads the settings again every few seconds, so a change
// made in the admin screen takes effect without a restart.
type WatchManager struct {
	Importer *Importer
	Store    *store.Store
	MainDir  string
	Interval time.Duration // scan interval of each watcher; zero means the default
	Reload   time.Duration // how often the settings are read; zero means the default
	Log      *slog.Logger

	mu      sync.Mutex
	running map[WatchFolder]context.CancelFunc
}

func (m *WatchManager) logger() *slog.Logger {
	if m.Log != nil {
		return m.Log
	}
	return slog.Default()
}

// Run blocks until ctx is cancelled.
func (m *WatchManager) Run(ctx context.Context) {
	var wg sync.WaitGroup
	defer wg.Wait()

	main := &Watcher{Importer: m.Importer, Dir: m.MainDir, Interval: m.Interval, Log: m.Log}
	wg.Add(1)
	go func() { defer wg.Done(); main.Run(ctx) }()

	reload := m.Reload
	if reload <= 0 {
		reload = reloadWatchEvery
	}
	for {
		m.Sync(ctx, &wg)
		select {
		case <-ctx.Done():
			m.stopAll()
			return
		case <-time.After(reload):
		}
	}
}

// Sync starts watchers for new entries and stops those that were removed or changed.
func (m *WatchManager) Sync(ctx context.Context, wg *sync.WaitGroup) {
	cfg, err := LoadWatchFolders(ctx, m.Store)
	if err != nil {
		if ctx.Err() == nil {
			m.logger().Error("watch folder settings unreadable", "error", err)
		}
		return
	}
	want := map[WatchFolder]bool{}
	paths := map[string]bool{}
	for _, f := range cfg.Folders {
		if f.Path == "" || samePath(f.Path, m.MainDir) || paths[f.Path] {
			continue
		}
		paths[f.Path] = true
		want[f] = true
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.running == nil {
		m.running = map[WatchFolder]context.CancelFunc{}
	}
	for f, cancel := range m.running {
		if !want[f] {
			cancel()
			delete(m.running, f)
			m.logger().Info("watch folder stopped", "dir", f.Path)
		}
	}
	for f := range want {
		if _, ok := m.running[f]; ok {
			continue
		}
		wctx, cancel := context.WithCancel(ctx)
		m.running[f] = cancel
		w := &Watcher{Importer: m.Importer, Dir: f.Path, FolderID: f.FolderID, Interval: m.Interval, Log: m.Log}
		wg.Add(1)
		go func() { defer wg.Done(); w.Run(wctx) }()
		m.logger().Info("watch folder started", "dir", f.Path, "folder", f.FolderID)
	}
}

func (m *WatchManager) stopAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for f, cancel := range m.running {
		cancel()
		delete(m.running, f)
	}
}
