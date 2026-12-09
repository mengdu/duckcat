package result

import (
	"duckcat/internal/db"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/mengdu/mo"
)

const maxExportHistory = 200

type ExportStatus string

const (
	ExportStatusRunning ExportStatus = "running"
	ExportStatusDone    ExportStatus = "done"
	ExportStatusFailed  ExportStatus = "failed"
)

type ExportRecord struct {
	ID        string       `json:"id"`
	FileName  string       `json:"fileName"`
	Path      string       `json:"path"`
	Format    string       `json:"format"`
	Size      int64        `json:"size"`
	Rows      int          `json:"rows"`
	Cols      int          `json:"cols"`
	Status    ExportStatus `json:"status"`
	Error     string       `json:"error,omitempty"`
	SQL       string       `json:"sql,omitempty"`
	CreatedAt time.Time    `json:"createdAt"`

	WrittenRows int  `json:"-"`
	Missing     bool `json:"-"`
}

type ExportHistoryState struct {
	Open          bool
	HasUnread     bool
	UnreadFailed  bool
	LastDir       string
	Items         []ExportRecord
	NowOverride   func() time.Time
	triggerHandle ui.Handle

	nextID         atomic.Uint64
	refreshSeq     uint64
	persistSeq     uint64
	lastWrittenSeq uint64
	persistMu      sync.Mutex
	persistWG      sync.WaitGroup
}

type exportHistoryFile struct {
	LastDir string         `json:"lastDir,omitempty"`
	Items   []ExportRecord `json:"items"`
}

func (h *ExportHistoryState) HasRunning() bool {
	return slices.ContainsFunc(h.Items, func(item ExportRecord) bool {
		return item.Status == ExportStatusRunning
	})
}

func (h *ExportHistoryState) RunningProgress() (written, total int, running bool) {
	for _, item := range h.Items {
		if item.Status != ExportStatusRunning {
			continue
		}
		running = true
		written += item.WrittenRows
		if item.Rows > 0 {
			total += item.Rows
		}
	}
	return written, total, running
}

func (h *ExportHistoryState) HasClearable() bool {
	return slices.ContainsFunc(h.Items, func(item ExportRecord) bool {
		return item.Status != ExportStatusRunning
	})
}

func (h *ExportHistoryState) MarkRead() {
	h.HasUnread = false
	h.UnreadFailed = false
}

func (h *ExportHistoryState) nextRecordID() string {
	return fmt.Sprintf("exp-%d-%d", time.Now().UnixNano(), h.nextID.Add(1))
}

func (a *Module) exportNow() time.Time {
	if a.ExportHistory.NowOverride != nil {
		return a.ExportHistory.NowOverride()
	}
	return time.Now()
}

func (a *Module) exportHistoryPath() string {
	if a.Host == nil || a.HomeDir == "" {
		return ""
	}
	return filepath.Join(a.HomeDir, "export_history.json")
}

func (a *Module) LoadExportHistory() {
	path := a.exportHistoryPath()
	if path == "" {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			mo.Warnf("load export history: %s", err)
		}
		return
	}
	var parsed exportHistoryFile
	if err := json.Unmarshal(data, &parsed); err != nil {
		mo.Warnf("parse export history: %s", err)
		return
	}
	items := make([]ExportRecord, 0, min(len(parsed.Items), maxExportHistory))
	for _, item := range parsed.Items {
		if item.Status == ExportStatusRunning {
			continue
		}
		if item.FileName == "" && item.Path != "" {
			item.FileName = filepath.Base(item.Path)
		}
		items = append(items, item)
		if len(items) >= maxExportHistory {
			break
		}
	}
	a.ExportHistory.Items = items
	a.ExportHistory.LastDir = parsed.LastDir
	if a.ExportHistory.LastDir == "" && len(items) > 0 && items[0].Path != "" {
		a.ExportHistory.LastDir = filepath.Dir(items[0].Path)
	}
}

func (a *Module) saveExportHistory() {
	path := a.exportHistoryPath()
	if path == "" {
		return
	}
	lastDir := a.ExportHistory.LastDir
	snapshot := make([]ExportRecord, 0, min(len(a.ExportHistory.Items), maxExportHistory))
	for _, item := range a.ExportHistory.Items {
		if item.Status == ExportStatusRunning {
			continue
		}
		snapshot = append(snapshot, item)
		if len(snapshot) >= maxExportHistory {
			break
		}
	}

	a.ExportHistory.persistSeq++
	seq := a.ExportHistory.persistSeq
	a.ExportHistory.persistWG.Add(1)
	go func() {
		defer a.ExportHistory.persistWG.Done()
		a.ExportHistory.persistMu.Lock()
		defer a.ExportHistory.persistMu.Unlock()
		if seq < a.ExportHistory.lastWrittenSeq {
			return
		}
		a.ExportHistory.lastWrittenSeq = seq
		if err := writeExportHistoryFile(path, lastDir, snapshot); err != nil {
			mo.Warnf("save export history: %s", err)
		}
	}()
}

func writeExportHistoryFile(path, lastDir string, items []ExportRecord) error {
	data, err := json.MarshalIndent(exportHistoryFile{LastDir: lastDir, Items: items}, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".export-history-*")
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
	return os.Rename(temp, path)
}

func (a *Module) FlushExportHistory() {
	a.ExportHistory.persistWG.Wait()
}

func (a *Module) beginExportRecord(id, path, format, sql string, rows, cols int) {
	rec := ExportRecord{
		ID:        id,
		FileName:  filepath.Base(path),
		Path:      path,
		Format:    format,
		SQL:       strings.TrimSpace(sql),
		Rows:      rows,
		Cols:      cols,
		Status:    ExportStatusRunning,
		CreatedAt: a.exportNow(),
	}
	a.ExportHistory.Items = append([]ExportRecord{rec}, a.ExportHistory.Items...)
	if len(a.ExportHistory.Items) > maxExportHistory {
		a.ExportHistory.Items = a.ExportHistory.Items[:maxExportHistory]
	}
}

func (a *Module) updateExportProgress(id string, written, total int) {
	rec := a.findExportRecord(id)
	if rec == nil || rec.Status != ExportStatusRunning {
		return
	}
	rec.WrittenRows = written
	if total > 0 {
		rec.Rows = total
	}
}

func (a *Module) finishExportRecord(id, path, format, sql string, rows, cols int, size int64, exportErr error) {
	idx := slices.IndexFunc(a.ExportHistory.Items, func(item ExportRecord) bool {
		return item.ID == id
	})
	if idx < 0 {
		rec := ExportRecord{
			ID:        id,
			FileName:  filepath.Base(path),
			Path:      path,
			Format:    format,
			SQL:       strings.TrimSpace(sql),
			Rows:      rows,
			Cols:      cols,
			CreatedAt: a.exportNow(),
		}
		a.ExportHistory.Items = append([]ExportRecord{rec}, a.ExportHistory.Items...)
		if len(a.ExportHistory.Items) > maxExportHistory {
			a.ExportHistory.Items = a.ExportHistory.Items[:maxExportHistory]
		}
		idx = 0
	}

	rec := &a.ExportHistory.Items[idx]
	rec.Missing = false
	if exportErr != nil {
		rec.Status = ExportStatusFailed
		rec.Error = exportErr.Error()
		rec.Size = 0
	} else {
		rec.Status = ExportStatusDone
		rec.Error = ""
		rec.Size = size
		rec.WrittenRows = rec.Rows
		if path != "" {
			a.ExportHistory.LastDir = filepath.Dir(path)
		}
	}

	if !a.ExportHistory.Open {
		a.ExportHistory.HasUnread = true
		a.ExportHistory.UnreadFailed = exportErr != nil
	}
	a.saveExportHistory()
}

func (a *Module) defaultExportPath(defaultName string) string {
	if a.ExportHistory.LastDir != "" && isExistingDir(a.ExportHistory.LastDir) {
		return filepath.Join(a.ExportHistory.LastDir, defaultName)
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if downloads := filepath.Join(home, "Downloads"); isExistingDir(downloads) {
			return filepath.Join(downloads, defaultName)
		}
		if isExistingDir(home) {
			return filepath.Join(home, defaultName)
		}
	}
	return defaultName
}

func isExistingDir(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

func (a *Module) ClearExportHistory() {
	kept := make([]ExportRecord, 0)
	for _, item := range a.ExportHistory.Items {
		if item.Status == ExportStatusRunning {
			kept = append(kept, item)
		}
	}
	a.ExportHistory.Items = kept
	a.ExportHistory.MarkRead()
	a.saveExportHistory()
}

func (a *Module) RemoveExportRecord(id string) {
	idx := slices.IndexFunc(a.ExportHistory.Items, func(item ExportRecord) bool {
		return item.ID == id
	})
	if idx < 0 || a.ExportHistory.Items[idx].Status == ExportStatusRunning {
		return
	}
	a.ExportHistory.Items = slices.Delete(a.ExportHistory.Items, idx, idx+1)
	a.saveExportHistory()
}

func (a *Module) RefreshExportHistoryFiles() {
	if a.Host == nil || (a.MainWindow == nil && a.DispatchOverride == nil) {
		return
	}
	type checkTarget struct {
		id   string
		path string
	}
	targets := make([]checkTarget, 0, len(a.ExportHistory.Items))
	for _, item := range a.ExportHistory.Items {
		if item.Status == ExportStatusDone && item.Path != "" {
			targets = append(targets, checkTarget{id: item.ID, path: item.Path})
		}
	}
	if len(targets) == 0 {
		return
	}

	a.ExportHistory.refreshSeq++
	seq := a.ExportHistory.refreshSeq
	window := a.MainWindow

	go func() {
		type checkResult struct {
			id      string
			missing bool
			size    int64
		}
		results := make([]checkResult, len(targets))
		for i, t := range targets {
			info, err := os.Stat(t.path)
			if err != nil {
				results[i] = checkResult{id: t.id, missing: os.IsNotExist(err)}
			} else {
				results[i] = checkResult{id: t.id, missing: false, size: info.Size()}
			}
		}

		a.DispatchFor(window, func() {
			if a.ExportHistory.refreshSeq != seq {
				return
			}
			byID := make(map[string]checkResult, len(results))
			for _, r := range results {
				byID[r.id] = r
			}
			for i := range a.ExportHistory.Items {
				item := &a.ExportHistory.Items[i]
				if r, ok := byID[item.ID]; ok {
					item.Missing = r.missing
					if !r.missing {
						item.Size = r.size
					}
				}
			}
		})
	}()
}

func (a *Module) findExportRecord(id string) *ExportRecord {
	for i := range a.ExportHistory.Items {
		if a.ExportHistory.Items[i].ID == id {
			return &a.ExportHistory.Items[i]
		}
	}
	return nil
}

func (a *Module) openExportedFile(c *ui.Context, id string) {
	rec := a.findExportRecord(id)
	if rec == nil || rec.Status != ExportStatusDone {
		return
	}
	if _, err := os.Stat(rec.Path); err != nil {
		if os.IsNotExist(err) {
			rec.Missing = true
			c.Toast("File no longer exists")
			return
		}
	}
	var err error
	if a.Host != nil && a.OpenPathOverride != nil {
		err = a.OpenPathOverride(rec.Path)
	} else if a.Host != nil && a.MainWindow != nil {
		err = mygo.Shell.OpenPath(rec.Path)
	}
	if err != nil {
		c.Toast("Failed to open file: " + err.Error())
	}
}

func (a *Module) revealExportedFile(c *ui.Context, id string) {
	rec := a.findExportRecord(id)
	if rec == nil || rec.Status != ExportStatusDone {
		return
	}
	if _, err := os.Stat(rec.Path); err != nil {
		if os.IsNotExist(err) {
			rec.Missing = true
			c.Toast("File no longer exists")
			return
		}
	}
	if a.Host != nil && a.RevealPathOverride != nil {
		a.RevealPathOverride(rec.Path)
	} else if a.Host != nil && a.MainWindow != nil {
		mygo.Shell.ShowItemInFolder(rec.Path)
	}
}

func formatExportSubtitle(item ExportRecord, now time.Time) string {
	switch item.Status {
	case ExportStatusRunning:
		if item.Rows > 0 && item.WrittenRows >= item.Rows {
			return "Finalizing…"
		}
		if item.Rows > 0 && item.WrittenRows > 0 {
			pct := min(99, item.WrittenRows*100/item.Rows)
			return fmt.Sprintf("Exporting… %d%% · %s / %s rows",
				pct,
				formatGroupedNumber(strconv.Itoa(item.WrittenRows)),
				formatGroupedNumber(strconv.Itoa(item.Rows)))
		}
		return "Exporting…"
	case ExportStatusFailed:
		if item.Error != "" {
			return "Failed · " + item.Error
		}
		return "Failed"
	}
	if item.Missing {
		return "Deleted"
	}

	parts := make([]string, 0, 3)
	parts = append(parts, db.FormatSize(item.Size))
	if item.Rows >= 0 {
		rowWord := "rows"
		if item.Rows == 1 {
			rowWord = "row"
		}
		parts = append(parts, fmt.Sprintf("%s %s", formatGroupedNumber(strconv.Itoa(item.Rows)), rowWord))
	}
	if rel, ok := formatColumnRelativeTime(item.CreatedAt, now); ok {
		parts = append(parts, rel)
	}
	return strings.Join(parts, " · ")
}

func compactExportSQL(sql string) string {
	compact := strings.Join(strings.Fields(sql), " ")
	const maxRunes = 240
	n := 0
	for i := range compact {
		if n == maxRunes {
			return compact[:i] + "…"
		}
		n++
	}
	return compact
}
