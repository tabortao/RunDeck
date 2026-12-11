config_add = '''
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
'''

manager_add = '''
// Import replaces the whole configuration: it stops the running apps,
// swaps in the backup's apps and settings, and saves. The view follows on
// its next poll.
func (m *Manager) Import(cfg Config) error {
	m.StopAll()
	for i := 0; i < 60; i++ {
		m.mu.Lock()
		busy := false
		for _, inst := range m.insts {
			if inst.cmd != nil || inst.launching {
				busy = true
				break
			}
		}
		m.mu.Unlock()
		if !busy {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	for _, inst := range m.insts {
		inst.logs.Close()
	}
	m.insts = make(map[string]*instance, len(cfg.Apps))
	m.order = nil
	m.cfg = Config{Version: 1, Settings: mergeSettings(cfg.Settings)}
	for _, a := range cfg.Apps {
		if a == nil {
			continue
		}
		c := *a
		normalizeApp(&c)
		m.cfg.Apps = append(m.cfg.Apps, &c)
		m.addInstance(&c)
	}
	m.touch()
	m.save()
	return nil
}
'''

p = 'src/config.go'
s = open(p, encoding='utf-8').read()
if 'func (s *Store) Export(' not in s:
    s += config_add
open(p, 'w', encoding='utf-8').write(s)

p = 'src/manager.go'
s = open(p, encoding='utf-8').read()
if 'func (m *Manager) Import(' not in s:
    s += manager_add
open(p, 'w', encoding='utf-8').write(s)
print('added')
