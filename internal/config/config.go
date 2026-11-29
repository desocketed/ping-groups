// Package config loads the TOML config and the token credential.
package config

import (
	"cmp"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Token     string `toml:"-"`
	TokenFile string `toml:"token_file"` // default $CREDENTIALS_DIRECTORY/token
	DataPath  string `toml:"data_path"`  // default $STATE_DIRECTORY/state.json
	LogLevel  string `toml:"log_level"`  // debug|info|warn|error
}

var ErrToken = errors.New("token file is empty")

// Load reads path (a missing file means defaults) and then the token.
// PING_GROUPS_LOG_LEVEL sets the default log level.
func Load(path string) (*Config, error) {
	c := &Config{
		TokenFile: filepath.Join(os.Getenv("CREDENTIALS_DIRECTORY"), "token"),
		DataPath:  filepath.Join(os.Getenv("STATE_DIRECTORY"), "state.json"),
		LogLevel:  cmp.Or(os.Getenv("PING_GROUPS_LOG_LEVEL"), "info"),
	}
	if _, err := toml.DecodeFile(path, c); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	b, err := os.ReadFile(c.TokenFile)
	if err != nil {
		return nil, err
	}
	if c.Token = strings.TrimSpace(string(b)); c.Token == "" {
		return nil, ErrToken
	}
	return c, nil
}
