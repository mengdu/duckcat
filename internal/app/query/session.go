package query

import (
	"duckcat/internal/app/savedquery"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"time"

	"github.com/mengdu/mo"
)

// Session restores workspace layout and query tabs. Results and running jobs
// are never persisted, and saved queries remain separate files.
type Session struct {
	Tabs          []sessionTab `json:"tabs"`
	Active        int          `json:"active"`
	UntitledSeq   int          `json:"untitledSeq"`
	SidebarHidden bool         `json:"sidebarHidden"`
}

type sessionTab struct {
	Title                  string           `json:"title"`
	SavedName              string           `json:"savedName,omitempty"`
	Database               string           `json:"database,omitempty"`
	Schema                 string           `json:"schema,omitempty"`
	Content                string           `json:"content"`
	UppercaseKeywords      bool             `json:"uppercaseKeywords,omitempty"`
	Preview                bool             `json:"preview,omitempty"`
	SavedPanel             savedquery.Panel `json:"savedPanel"`
	SavedContent           string           `json:"savedContent"`
	SavedDatabase          string           `json:"savedDatabase,omitempty"`
	SavedSchema            string           `json:"savedSchema,omitempty"`
	SavedUppercaseKeywords bool             `json:"savedUppercaseKeywords,omitempty"`
	SoftWrap               bool             `json:"softWrap,omitempty"`
	UseTabs                bool             `json:"useTabs,omitempty"`
	MaxRows                int              `json:"maxRows,omitempty"`
	SideBySide             bool             `json:"sideBySide,omitempty"`
	SplitPercent           float32          `json:"splitPercent,omitempty"`
}

type sessionStore struct {
	mu       sync.Mutex
	path     string
	snapshot Session
	timer    *time.Timer
	pending  bool
}

func (a *Module) RestoreSession() {
	path := filepath.Join(a.HomeDir, "state.json")
	var state Session
	data, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(data, &state)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		mo.Warnf("restore query session: %s", err)
	}
	if err != nil {
		state = Session{Active: -1}
	}
	a.session = &sessionStore{path: path, snapshot: state}
	// Older state files omit sidebarHidden and keep the sidebar visible.
	a.SidebarHidden = state.SidebarHidden
	a.untitledSeq = max(0, state.UntitledSeq)
	for _, saved := range state.Tabs {
		tab := &Tab{
			ID: a.nextTabID(), Title: saved.Title, SavedName: saved.SavedName,
			Database: saved.Database, Schema: saved.Schema, Content: saved.Content,
			UppercaseKeywords: saved.UppercaseKeywords,
			Temporarily:       saved.Preview, savedPanel: saved.SavedPanel,
			savedContent: saved.SavedContent, savedDatabase: saved.SavedDatabase, savedSchema: saved.SavedSchema,
			savedUppercaseKeywords: saved.SavedUppercaseKeywords,
			SoftWrap:               saved.SoftWrap, UseTabs: saved.UseTabs, MaxRows: saved.MaxRows, SplitPercent: saved.SplitPercent, SideBySide: saved.SideBySide, lastCursorLine: -1,
		}
		a.Tabs = append(a.Tabs, tab)
	}
	if len(a.Tabs) > 0 {
		index := state.Active
		if index < 0 || index >= len(a.Tabs) {
			index = 0
		}
		a.ActiveTabID = a.Tabs[index].ID
		a.activePanelID = a.Tabs[index].SavedName
	}
}

func (a *Module) RememberSession() {
	store := a.session
	if store == nil {
		return
	}
	state := Session{Active: -1, UntitledSeq: a.untitledSeq, SidebarHidden: a.SidebarHidden}
	for i, tab := range a.Tabs {
		content := tab.Content
		if tab.Editor != nil && tab.Editor.Buffer.Version() != tab.editorVersion {
			content = tab.Editor.Buffer.String()
		}
		state.Tabs = append(state.Tabs, sessionTab{
			Title: tab.Title, SavedName: tab.SavedName, Database: tab.Database, Schema: tab.Schema, Content: content,
			UppercaseKeywords: tab.UppercaseKeywords,
			Preview:           tab.Temporarily, SavedPanel: tab.savedPanel, SavedContent: tab.savedContent,
			SavedDatabase: tab.savedDatabase, SavedSchema: tab.savedSchema, SoftWrap: tab.SoftWrap,
			SavedUppercaseKeywords: tab.savedUppercaseKeywords,
			UseTabs:                tab.UseTabs,
			MaxRows:                tab.MaxRows, SplitPercent: tab.SplitPercent, SideBySide: tab.SideBySide,
		})
		if tab.ID == a.ActiveTabID {
			state.Active = i
		}
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if reflect.DeepEqual(store.snapshot, state) {
		return
	}
	store.snapshot = state
	store.pending = true
	if store.timer != nil {
		store.timer.Stop()
	}
	store.timer = time.AfterFunc(400*time.Millisecond, store.flush)
}

func (s *sessionStore) flush() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.timer != nil {
		s.timer.Stop()
	}
	if !s.pending {
		return
	}
	if err := s.write(); err != nil {
		mo.Warnf("save query session: %s", err)
		return
	}
	s.pending = false
}

// Write beside the destination and rename, so an interrupted write leaves the old session intact.
func (s *sessionStore) write() error {
	data, err := json.MarshalIndent(s.snapshot, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(s.path), ".state-*")
	if err != nil {
		return err
	}
	temp := file.Name()
	defer os.Remove(temp)
	_, writeErr := file.Write(data)
	syncErr := file.Sync()
	closeErr := file.Close()
	if err = errors.Join(writeErr, syncErr, closeErr); err != nil {
		return err
	}
	return os.Rename(temp, s.path)
}

func (a *Module) FlushSession() {
	a.RememberSession()
	if a.session != nil {
		a.session.flush()
	}
}
