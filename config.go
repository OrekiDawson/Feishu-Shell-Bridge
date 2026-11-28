package main

import (
	"errors"
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Config struct {
	AppID             string        `yaml:"app_id"`
	AppSecret         string        `yaml:"app_secret"`
	CredentialsFile   string        `yaml:"credentials_file"`
	Domain            string        `yaml:"domain"`
	OwnerOpenID       string        `yaml:"owner_open_id"`
	VerificationToken string        `yaml:"verification_token"`
	EncryptKey        string        `yaml:"encrypt_key"`
	AllowedOpenIDs    []string      `yaml:"allowed_open_ids"`
	Shell             string        `yaml:"shell"`
	WorkingDir        string        `yaml:"working_dir"`
	OutputBatchMS     int           `yaml:"output_batch_ms"`
	MaxMessageBytes   int           `yaml:"max_message_bytes"`
	DedupeTTL         time.Duration `yaml:"dedupe_ttl"`
}

const defaultDedupeTTL = 10 * time.Minute

func LoadConfig(path string) (Config, error) {
	var c Config
	b, e := os.ReadFile(path)
	if e != nil {
		return c, fmt.Errorf("read config: %w", e)
	}
	if e = yaml.Unmarshal(b, &c); e != nil {
		return c, e
	}
	if c.AppSecret == "" && c.CredentialsFile != "" {
		secretPath := c.CredentialsFile
		if !filepath.IsAbs(secretPath) {
			secretPath = filepath.Join(filepath.Dir(path), secretPath)
		}
		secret, err := os.ReadFile(secretPath)
		if err != nil {
			return c, fmt.Errorf("read credentials: %w", err)
		}
		c.AppSecret = strings.TrimSpace(string(secret))
	}
	if c.AppID == "" || c.AppSecret == "" || len(c.AllowedOpenIDs) == 0 {
		return c, errors.New("app_id, app_secret and allowed_open_ids are required")
	}
	if c.OutputBatchMS <= 0 {
		c.OutputBatchMS = 120
	}
	if c.MaxMessageBytes <= 0 {
		c.MaxMessageBytes = 2800
	}
	if c.DedupeTTL <= 0 {
		c.DedupeTTL = 10 * time.Minute
	}
	return c, nil
}
func (c Config) Allowed(id string) bool {
	for _, v := range c.AllowedOpenIDs {
		if strings.TrimSpace(v) == id {
			return true
		}
	}
	return false
}
