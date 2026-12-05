package service

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const panelFileExtension = ".sql"

type Panel struct {
	Id      string
	Title   string
	DBName  string
	Schema  string
	Content *string
}

type PanelService struct {
	dir *string
}

type panelMeta struct {
	Id     string `yaml:"id"`
	Name   string `yaml:"name"`
	DBName string `yaml:"dbname"`
	Schema string `yaml:"schema"`
}

func NewPanelService(dir string) *PanelService {
	return &PanelService{dir: &dir}
}

func (p *PanelService) GetPanels() ([]Panel, error) {
	dir, err := p.directory()
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return []Panel{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read panel directory: %w", err)
	}

	panels := make([]Panel, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 || filepath.Ext(entry.Name()) != panelFileExtension {
			continue
		}

		id := strings.TrimSuffix(entry.Name(), panelFileExtension)
		panel, err := p.readPanel(id)
		if err != nil {
			return nil, fmt.Errorf("read panel %q: %w", id, err)
		}
		panels = append(panels, *panel)
	}

	sort.Slice(panels, func(i, j int) bool {
		return panels[i].Id < panels[j].Id
	})
	return panels, nil
}

func (p *PanelService) GetPanel(id string) (*Panel, error) {
	if err := validatePanelID(id); err != nil {
		return nil, err
	}
	return p.readPanel(id)
}

func (p *PanelService) SavePanel(panel Panel) (*Panel, error) {
	dir, err := p.directory()
	if err != nil {
		return nil, err
	}
	isNew := panel.Id == ""
	if isNew {
		panel.Id = strconv.FormatInt(time.Now().UnixNano(), 16)
	} else if err := validatePanelID(panel.Id); err != nil {
		return nil, err
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create panel directory: %w", err)
	}

	// A timestamp collision is unlikely, but never overwrite a different new panel.
	if isNew {
		for {
			path := filepath.Join(dir, panel.Id+panelFileExtension)
			if _, statErr := os.Stat(path); errors.Is(statErr, os.ErrNotExist) {
				break
			} else if statErr != nil {
				return nil, fmt.Errorf("inspect panel file: %w", statErr)
			}
			panel.Id = strconv.FormatInt(time.Now().UnixNano(), 16)
		}
	}

	data, err := marshalPanel(panel)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, panel.Id+panelFileExtension), data, 0o600); err != nil {
		return nil, fmt.Errorf("save panel %q: %w", panel.Id, err)
	}
	return &panel, nil
}

func (p *PanelService) DeletePanel(id string) error {
	if err := validatePanelID(id); err != nil {
		return err
	}
	dir, err := p.directory()
	if err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(dir, id+panelFileExtension)); err != nil {
		return fmt.Errorf("delete panel %q: %w", id, err)
	}
	return nil
}

func (p *PanelService) readPanel(id string) (*Panel, error) {
	if err := validatePanelID(id); err != nil {
		return nil, err
	}
	dir, err := p.directory()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(filepath.Join(dir, id+panelFileExtension))
	if err != nil {
		return nil, err
	}
	panel, err := unmarshalPanel(data)
	if err != nil {
		return nil, err
	}
	if panel.Id != id {
		return nil, fmt.Errorf("metadata id %q does not match filename id %q", panel.Id, id)
	}
	return panel, nil
}

func (p *PanelService) directory() (string, error) {
	if p == nil || p.dir == nil || strings.TrimSpace(*p.dir) == "" {
		return "", errors.New("panel directory is not configured")
	}
	return *p.dir, nil
}

func validatePanelID(id string) error {
	if id == "" {
		return errors.New("panel id is empty")
	}
	for _, r := range id {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')) {
			return fmt.Errorf("invalid panel id %q: expected lowercase hexadecimal", id)
		}
	}
	return nil
}

func marshalPanel(panel Panel) ([]byte, error) {
	meta, err := yaml.Marshal(panelMeta{
		Id:     panel.Id,
		Name:   panel.Title,
		DBName: panel.DBName,
		Schema: panel.Schema,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal panel metadata: %w", err)
	}

	content := ""
	if panel.Content != nil {
		content = *panel.Content
	}
	return []byte("---\n" + string(meta) + "---\n" + content), nil
}

func unmarshalPanel(data []byte) (*Panel, error) {
	reader := bufio.NewReader(bytes.NewReader(data))
	line, err := reader.ReadString('\n')
	if err != nil || strings.TrimSpace(line) != "---" {
		return nil, errors.New("missing YAML metadata header")
	}

	var meta bytes.Buffer
	for {
		line, err = reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("read YAML metadata header: %w", err)
		}
		if strings.TrimSpace(line) == "---" {
			break
		}
		meta.WriteString(line)
		if errors.Is(err, io.EOF) {
			return nil, errors.New("unterminated YAML metadata header")
		}
	}

	var metadata panelMeta
	if err := yaml.Unmarshal(meta.Bytes(), &metadata); err != nil {
		return nil, fmt.Errorf("parse YAML metadata: %w", err)
	}
	if err := validatePanelID(metadata.Id); err != nil {
		return nil, fmt.Errorf("invalid metadata: %w", err)
	}

	content, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("read panel content: %w", err)
	}
	text := string(content)
	return &Panel{
		Id:      metadata.Id,
		Title:   metadata.Name,
		DBName:  metadata.DBName,
		Schema:  metadata.Schema,
		Content: &text,
	}, nil
}
