package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// RestartPolicy says what RunDeck does when a process ends on its own.
type RestartPolicy string

const (
	RestartNever     RestartPolicy = "never"
	RestartOnFailure RestartPolicy = "on-failure"
	RestartAlways    RestartPolicy = "always"
)

// AppConfig is one managed web app (or any executable).
type AppConfig struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Exe  string `json:"exe"`
	Args string `json:"args"`
	Dir  string `json:"dir"`
	// URL is the page RunDeck opens in the browser once the app runs.
	URL string `json:"url"`
	// Env holds one KEY=VALUE per line.
	Env       string        `json:"env"`
	AutoStart bool          `json:"autoStart"`
	Policy    RestartPolicy `json:"restartPolicy"`
	// RestartDelaySec is how long RunDeck waits before restarting.
	RestartDelaySec int `json:"restartDelaySec"`
	// MaxRestarts caps restarts; 0 means no cap.
	MaxRestarts int `json:"maxRestarts"`
}

// Settings are app-wide options.
type Settings struct {
	Appearance    string  `json:"appearance"`
	Language      string  `json:"language"`
	RunAtLogin    bool    `json:"runAtLogin"`
	CloseToTray   bool    `json:"closeToTray"`
	StartAutoApps bool    `json:"startAutoApps"`
	LogLines      int     `json:"logLines"`
	SplitPercent  float32 `json:"splitPercent"`
}

// Config is the persisted document.
type Config struct {
	Version  int          `json:"version"`
	Apps     []*AppConfig `json:"apps"`
	Settings Settings     `json:"settings"`
}

func defaultSettings() Settings {
	return Settings{
		Appearance:    appearanceSystem,
		Language:      string(LangZh),
		RunAtLogin:    false,
		CloseToTray:   true,
		StartAutoApps: true,
		LogLines:      2000,
		SplitPercent:  62,
	}
}

// Store reads and writes the config file under %APPDATA%\RunDeck.
type Store struct {
	mu     sync.Mutex
	path   string
	logDir string
	exe    string
}

func newStore() (*Store, error) {
	base := os.Getenv("RUNDECK_HOME")
	if base == "" {
		base = os.Getenv("APPDATA")
	}
	if base == "" {
		home, err := os.UserConfigDir()
		if err != nil {
			return nil, err
		}
		base = home
	}
	dir := filepath.Join(base, "RunDeck")
	if err := os.MkdirAll(filepath.Join(dir, "logs"), 0o755); err != nil {
		return nil, err
	}
	exe, _ := os.Executable()
	return &Store{
		path:   filepath.Join(dir, "config.json"),
		logDir: filepath.Join(dir, "logs"),
		exe:    exe,
	}, nil
}

func (s *Store) Path() string   { return s.path }
func (s *Store) LogDir() string { return s.logDir }
func (s *Store) Dir() string    { return filepath.Dir(s.path) }

// Revision identifies what is on disk now, so the running app can notice a
// config written by another process.
func (s *Store) Revision() string {
	st, err := os.Stat(s.path)
	if err != nil {
		return "missing"
	}
	return fmt.Sprintf("%d-%d", st.ModTime().UnixNano(), st.Size())
}

// LoadError reads the config and reports what went wrong, unlike Load which
// falls back to defaults.
func (s *Store) LoadError() (Config, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.path)
	if err != nil {
		return Config{Version: 1, Settings: defaultSettings()}, err
	}
	cfg, err := DecodeConfig(data)
	if err != nil {
		return Config{Version: 1, Settings: defaultSettings()}, err
	}
	return cfg, nil
}

// Load returns the config on disk, or defaults when it is missing or broken.
func (s *Store) Load() Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg := Config{Version: 1, Settings: defaultSettings()}
	data, err := os.ReadFile(s.path)
	if err != nil {
		return cfg
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{Version: 1, Settings: defaultSettings()}
	}
	cfg.Version = 1
	cfg.Settings = mergeSettings(cfg.Settings)
	apps := cfg.Apps[:0]
	for _, a := range cfg.Apps {
		if a == nil || strings.TrimSpace(a.Name) == "" && strings.TrimSpace(a.Exe) == "" {
			continue
		}
		normalizeApp(a)
		apps = append(apps, a)
	}
	cfg.Apps = apps
	return cfg
}

func mergeSettings(s Settings) Settings {
	d := defaultSettings()
	if s.LogLines <= 0 {
		s.LogLines = d.LogLines
	}
	if s.LogLines < 100 {
		s.LogLines = 100
	}
	if s.Language != string(LangZh) && s.Language != string(LangEn) {
		s.Language = string(LangZh)
	}
	switch s.Appearance {
	case appearanceSystem, appearanceLight, appearanceDark:
	default:
		s.Appearance = appearanceSystem
	}
	if s.SplitPercent < 20 || s.SplitPercent > 90 {
		s.SplitPercent = d.SplitPercent
	}
	return s
}

func normalizeApp(a *AppConfig) {
	if a.ID == "" {
		a.ID = newID()
	}
	a.Name = strings.TrimSpace(a.Name)
	if a.Name == "" {
		a.Name = strings.TrimSpace(filepath.Base(a.Exe))
	}
	a.Exe = strings.TrimSpace(a.Exe)
	a.Dir = strings.TrimSpace(a.Dir)
	a.URL = normalizeURL(a.URL)
	switch a.Policy {
	case RestartNever, RestartOnFailure, RestartAlways:
	default:
		a.Policy = RestartNever
	}
	if a.RestartDelaySec <= 0 {
		a.RestartDelaySec = 3
	}
	if a.MaxRestarts < 0 {
		a.MaxRestarts = 0
	}
}

// Save writes the config atomically.
func (s *Store) Save(cfg Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg.Version = 1
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.path); err != nil {
		// Windows can refuse the rename while another handle holds it.
		if writeErr := os.WriteFile(s.path, data, 0o644); writeErr != nil {
			return errors.Join(err, writeErr)
		}
		_ = os.Remove(tmp)
	}
	return nil
}

func newID() string {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("app-%d", os.Getpid())
	}
	return hex.EncodeToString(b[:])
}

// normalizeURL turns "127.0.0.1:8000" into a URL a browser opens.
func normalizeURL(raw string) string {
	u := strings.TrimSpace(strings.Trim(raw, "\""))
	if u == "" {
		return ""
	}
	lower := strings.ToLower(u)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		return u
	}
	if !strings.Contains(u, " ") {
		return "http://" + u
	}
	return u
}

// parseEnv turns "A=1\nB=2" into env entries, ignoring blanks and comments.
func parseEnv(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if !strings.Contains(line, "=") {
			continue
		}
		out = append(out, line)
	}
	return out
}

// splitArgs splits a command line the way most shells would, honoring quotes.
func splitArgs(s string) []string {
	var (
		out     []string
		cur     strings.Builder
		quote   rune
		hasWord bool
	)
	flush := func() {
		if hasWord {
			out = append(out, cur.String())
			cur.Reset()
			hasWord = false
		}
	}
	for _, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
				hasWord = true
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote = r
			hasWord = true
		case r == ' ' || r == '\t':
			flush()
		default:
			cur.WriteRune(r)
			hasWord = true
		}
	}
	flush()
	return out
}

// Export copies the config file to path, for a backup.
func (s *Store) Export(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// DecodeConfig reads a backup, repairing what a hand-edited file may get
// wrong: missing ids, duplicate ids, broken URLs, unknown policies.
func DecodeConfig(data []byte) (Config, error) {
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	if cfg.Version == 0 {
		cfg.Version = 1
	}
	cfg.Settings = mergeSettings(cfg.Settings)

	seen := make(map[string]bool, len(cfg.Apps))
	apps := make([]*AppConfig, 0, len(cfg.Apps))
	for _, a := range cfg.Apps {
		if a == nil {
			continue
		}
		normalizeApp(a)
		for seen[a.ID] {
			a.ID = newID()
		}
		seen[a.ID] = true
		apps = append(apps, a)
	}
	cfg.Apps = apps
	return cfg, nil
}
