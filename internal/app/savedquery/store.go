package savedquery

import (
	"duckcat/internal/db"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

// Store performs saved-query file operations without retaining UI state. A
// value copy can safely be captured by a worker while the workspace changes.
type Store struct {
	HomeDir string
	DB      *db.DB
}

func (a *Store) List() ([]Panel, error) {
	dir := filepath.Join(a.HomeDir, "panels")
	pattern := fmt.Sprintf("%s/*.json", dir)
	files, err := filepath.Glob(pattern)
	if err != nil || len(files) == 0 {
		return nil, err
	}
	rows, err := a.DB.DB.Query(`select Title, Database, Schema, Content, CreatedAt, UpdatedAt,
		coalesce(UppercaseKeywords, false)
		from read_json(?, columns = {
			Title: 'VARCHAR', Database: 'VARCHAR', Schema: 'VARCHAR', Content: 'VARCHAR',
			CreatedAt: 'VARCHAR', UpdatedAt: 'VARCHAR', UppercaseKeywords: 'BOOLEAN'
		})
		order by Title asc`, pattern)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	arr, err := db.ScanRows(rows, func(v *Panel) []any {
		return []any{&v.Title, &v.Database, &v.Schema, &v.Content, &v.CreatedAt, &v.UpdatedAt, &v.UppercaseKeywords}
	})
	if err != nil {
		return nil, err
	}

	return arr, nil
}

func (a *Store) Save(panel Panel) error {
	panel.Title = strings.TrimSpace(panel.Title)
	if err := ValidateName(panel.Title); err != nil {
		return err
	}
	isNew := panel.CreatedAt == ""
	dir := filepath.Join(a.HomeDir, "panels")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	if panel.CreatedAt == "" {
		panel.CreatedAt = time.Now().Format(time.RFC3339)
	}
	panel.UpdatedAt = time.Now().Format(time.RFC3339)

	buf, err := json.Marshal(panel)
	if err != nil {
		return err
	}

	filename := filepath.Join(dir, fmt.Sprintf("%s.json", panel.Title))
	if !isNew {
		return os.WriteFile(filename, buf, 0o644)
	}
	// New queries must not overwrite an existing file with the same name.
	file, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		return errors.New("A query with this name already exists.")
	}
	if err != nil {
		return err
	}
	_, writeErr := file.Write(buf)
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		os.Remove(filename)
		return err
	}
	return nil
}

func (a *Store) Rename(oldTitle, newTitle string) (Panel, error) {
	oldTitle = strings.TrimSpace(oldTitle)
	newTitle = strings.TrimSpace(newTitle)
	if err := ValidateName(newTitle); err != nil {
		return Panel{}, err
	}
	dir := filepath.Join(a.HomeDir, "panels")
	oldPath := filepath.Join(dir, fmt.Sprintf("%s.json", oldTitle))
	data, err := os.ReadFile(oldPath)
	if err != nil {
		return Panel{}, err
	}
	var panel Panel
	if err := json.Unmarshal(data, &panel); err != nil {
		return Panel{}, err
	}
	panel.Title = newTitle
	panel.UpdatedAt = time.Now().Format(time.RFC3339)
	if oldTitle == newTitle {
		if err := a.Save(panel); err != nil {
			return Panel{}, err
		}
		return panel, nil
	}
	newPath := filepath.Join(dir, fmt.Sprintf("%s.json", newTitle))
	buf, err := json.Marshal(panel)
	if err != nil {
		return Panel{}, err
	}
	file, err := os.OpenFile(newPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		return Panel{}, errors.New("A query with this name already exists.")
	}
	if err != nil {
		return Panel{}, err
	}
	_, writeErr := file.Write(buf)
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		os.Remove(newPath)
		return Panel{}, err
	}
	if err := os.Remove(oldPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return panel, err
	}
	return panel, nil
}

func (a *Store) Delete(panel Panel) error {
	dir := filepath.Join(a.HomeDir, "panels")
	return os.Remove(filepath.Join(dir, fmt.Sprintf("%s.json", panel.Title)))
}

func ValidateName(name string) error {
	if name == "" {
		return errors.New("Enter a query name.")
	}
	if name == "." || name == ".." || strings.ContainsAny(name, `/\\`) || strings.ContainsFunc(name, unicode.IsControl) {
		return errors.New("Names cannot contain path separators or control characters.")
	}
	return nil
}
