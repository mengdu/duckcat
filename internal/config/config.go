package config

import (
	"errors"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Attach struct {
	Id       int64  `yaml:"id"`
	Title    string `yaml:"title"`
	Type     string `yaml:"type"`
	Path     string `yaml:"path"`
	Alias    string `yaml:"alias"`
	Manual   bool   `yaml:"manual"` // Manual attach
	Readonly bool   `yaml:"readonly"`
}

type Appearance struct {
	BorderWidth float32 `yaml:"borderWidth,omitempty"`
	Theme       string  `yaml:"theme,omitempty"`
	Appearance  string  `yaml:"appearance,omitempty"` // "", "system", "light", "dark"
	Zoom        float32 `yaml:"zoom,omitempty"`
}

type Config struct {
	Appearance Appearance `yaml:"appearance"`
	Attachs    []Attach   `yaml:"attachs,omitempty"`
	Extensions []string   `yaml:"extensions,omitempty"`
}

func Load(file string) (*Config, error) {
	conf := &Config{}
	if _, err := os.Stat(file); errors.Is(err, os.ErrNotExist) {
		return conf, nil
	} else if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	if err := yaml.Unmarshal(data, conf); err != nil {
		return nil, fmt.Errorf("parse %s fail: %w", file, err)
	}

	return conf, nil
}

func Save(file string, data *Config) error {
	buf, err := yaml.Marshal(data)
	if err != nil {
		return err
	}

	return os.WriteFile(file, buf, 0600)
}
