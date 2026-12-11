package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Status is where an app is in its life cycle.
type Status int

const (
	StatusStopped Status = iota
	StatusStarting
	StatusRunning
	StatusStopping
	StatusRestarting
	StatusCrashed
)

func (s Status) Label() string {
	switch s {
	case StatusStarting:
		return "启动中"
	case StatusRunning:
		return "运行中"
	case StatusStopping:
		return "停止中"
	case StatusRestarting:
		return "等待重启"
	case StatusCrashed:
		return "已退出"
	default:
		return "已停止"
	}
}

// Busy reports whether the app is between start and stop.
func (s Status) Busy() bool {
	return s == StatusStarting || s == StatusRunning || s == StatusStopping || s == StatusRestarting
}

// AppState is a snapshot of one app, safe to read from the UI.
type AppState struct {
	Config    AppConfig
	Status    Status
	PID       int
	StartedAt time.Time
	Restarts  int
	ExitCode  int
	LastErr   string
	LogVer    uint64
	LogLines  int
}

type instance struct {
	cfg AppConfig

	status    Status
	pid       int
	startedAt time.Time
	restarts  int
	exitCode  int
	lastErr   string

	logs *LogBuffer

	cmd       *exec.Cmd
	job       *jobObject
	launching bool
	stopReq   bool
}

// Manager owns the apps: their config, their processes and their logs.
type Manager struct {
	mu        sync.Mutex
	store     *Store
	cfg       Config
	insts     map[string]*instance
	order     []string
	quit      bool
	version   uint64
	configRev string
}

func newManager(store *Store) *Manager {
	m := &Manager{store: store, insts: map[string]*instance{}}
	m.cfg = store.Load()
	for _, a := range m.cfg.Apps {
		m.addInstance(a)
	}
	m.configRev = store.Revision()
	return m
}

func (m *Manager) addInstance(cfg *AppConfig) *instance {
	inst := &instance{cfg: *cfg, status: StatusStopped}
	inst.logs = newLogBuffer(m.cfg.Settings.LogLines)
	inst.logs.SetFile(filepath.Join(m.store.LogDir(), logFileName(cfg)))
	m.insts[cfg.ID] = inst
	m.order = append(m.order, cfg.ID)
	return inst
}

func logFileName(cfg *AppConfig) string {
	safe := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			return r
		case r == '-' || r == '_':
			return r
		}
		return '_'
	}, cfg.Name)
	if safe == "" {
		safe = "app"
	}
	id := cfg.ID
	if len(id) > 6 {
		id = id[:6]
	}
	return safe + "-" + id + ".log"
}

// Version counts changes, so the UI knows when to sync again.
func (m *Manager) Version() uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.version
}

func (m *Manager) touch() {
	m.version++
}

// Snapshot returns every app in display order.
func (m *Manager) Snapshot() ([]AppState, int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]AppState, 0, len(m.order))
	running := 0
	for _, id := range m.order {
		inst := m.insts[id]
		if inst == nil {
			continue
		}
		ver, lines := inst.logs.Snapshot()
		out = append(out, AppState{
			Config:    inst.cfg,
			Status:    inst.status,
			PID:       inst.pid,
			StartedAt: inst.startedAt,
			Restarts:  inst.restarts,
			ExitCode:  inst.exitCode,
			LastErr:   inst.lastErr,
			LogVer:    ver,
			LogLines:  len(lines),
		})
		if inst.status == StatusRunning {
			running++
		}
	}
	return out, running
}

func (m *Manager) Settings() Settings {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cfg.Settings
}

func (m *Manager) save() {
	// The caller holds the lock; the snapshot keeps the write consistent.
	cfg := Config{Version: 1, Apps: make([]*AppConfig, 0, len(m.order)), Settings: m.cfg.Settings}
	for _, id := range m.order {
		if inst := m.insts[id]; inst != nil {
			c := inst.cfg
			cfg.Apps = append(cfg.Apps, &c)
		}
	}
	_ = m.store.Save(cfg)
	m.configRev = m.store.Revision()
}

func (m *Manager) appList() []AppConfig {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]AppConfig, 0, len(m.order))
	for _, id := range m.order {
		if inst := m.insts[id]; inst != nil {
			out = append(out, inst.cfg)
		}
	}
	return out
}

// Start launches one app unless it is already running or starting.
func (m *Manager) Start(id string) {
	m.mu.Lock()
	inst := m.insts[id]
	if inst == nil || inst.launching || inst.cmd != nil || inst.status == StatusRunning {
		m.mu.Unlock()
		return
	}
	inst.stopReq = false
	inst.restarts = 0
	m.mu.Unlock()
	m.launch(inst)
}

func (m *Manager) launch(inst *instance) {
	m.mu.Lock()
	if m.quit || inst.launching || inst.cmd != nil {
		m.mu.Unlock()
		return
	}
	inst.launching = true
	inst.status = StatusStarting
	inst.lastErr = ""
	cfg := inst.cfg
	logs := inst.logs
	m.touch()
	m.mu.Unlock()

	cmd, job, err := startProcess(cfg, logs)

	m.mu.Lock()
	inst.launching = false
	if err != nil {
		inst.status = StatusCrashed
		inst.pid = 0
		inst.lastErr = err.Error()
		m.touch()
		m.mu.Unlock()
		logs.WriteLine("✖ failed to start: " + err.Error())
		return
	}
	inst.cmd = cmd
	inst.job = job
	inst.pid = cmd.Process.Pid
	inst.startedAt = time.Now()
	// A stop may have come in while the process was starting.
	stopping := inst.stopReq
	if stopping {
		inst.status = StatusStopping
	} else {
		inst.status = StatusRunning
	}
	m.touch()
	m.mu.Unlock()

	logs.WriteLine(fmt.Sprintf("▶ started  PID %d  %s", cmd.Process.Pid, cfg.Exe))
	logs.WriteLine(fmt.Sprintf("  in %s", workingDir(cfg)))
	go m.wait(inst, cmd, job)
	if stopping {
		m.stopInstance(inst)
	}
}

func workingDir(cfg AppConfig) string {
	if cfg.Dir != "" {
		return cfg.Dir
	}
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return wd
}

// wait reaps the process and decides whether to restart it.
func (m *Manager) wait(inst *instance, cmd *exec.Cmd, job *jobObject) {
	_ = cmd.Wait()
	code := -1
	if cmd.ProcessState != nil {
		code = cmd.ProcessState.ExitCode()
	}
	job.close()

	m.mu.Lock()
	if inst.cmd != cmd {
		// A newer process took over; this one is history.
		m.mu.Unlock()
		return
	}
	inst.cmd = nil
	inst.job = nil
	inst.pid = 0
	inst.exitCode = code

	stopped := inst.stopReq
	inst.stopReq = false
	policy := inst.cfg.Policy
	maxRestarts := inst.cfg.MaxRestarts
	delay := time.Duration(inst.cfg.RestartDelaySec) * time.Second

	restart := false
	attempt := inst.restarts
	switch {
	case stopped || m.quit:
		inst.status = StatusStopped
		inst.restarts = 0
	case policy == RestartAlways || (policy == RestartOnFailure && code != 0):
		if maxRestarts > 0 && inst.restarts >= maxRestarts {
			inst.status = StatusCrashed
			inst.lastErr = fmt.Sprintf("已达最大重启次数（%d）", maxRestarts)
		} else {
			inst.restarts++
			attempt = inst.restarts
			inst.status = StatusRestarting
			restart = true
		}
	case code == 0:
		inst.status = StatusStopped
	default:
		inst.status = StatusCrashed
		inst.lastErr = fmt.Sprintf("进程退出，代码 %d", code)
	}
	m.touch()
	m.mu.Unlock()

	if stopped {
		inst.logs.WriteLine("■ stopped")
	} else {
		inst.logs.WriteLine(fmt.Sprintf("● exited with code %d", code))
	}
	if restart {
		inst.logs.WriteLine(fmt.Sprintf("↻ restarting in %s (attempt %d)", delay, attempt))
		go func() {
			time.Sleep(delay)
			m.mu.Lock()
			ok := !m.quit && inst.cmd == nil && inst.status == StatusRestarting
			m.mu.Unlock()
			if ok {
				m.launch(inst)
			}
		}()
	}
}

// Stop asks one app to stop, killing its whole process tree.
func (m *Manager) Stop(id string) {
	m.mu.Lock()
	inst := m.insts[id]
	m.mu.Unlock()
	if inst == nil {
		return
	}
	m.stopInstance(inst)
}

func (m *Manager) stopInstance(inst *instance) {
	m.mu.Lock()
	if inst.status == StatusRestarting {
		inst.status = StatusStopped
		inst.restarts = 0
		m.touch()
		m.mu.Unlock()
		inst.logs.WriteLine("■ stopped (restart cancelled)")
		return
	}
	if inst.cmd == nil && !inst.launching {
		if inst.status != StatusStopped {
			inst.status = StatusStopped
			m.touch()
		}
		m.mu.Unlock()
		return
	}
	inst.stopReq = true
	inst.status = StatusStopping
	cmd, job := inst.cmd, inst.job
	pid := inst.pid
	m.touch()
	m.mu.Unlock()

	if job != nil {
		job.terminate()
	}
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
	if job == nil && pid > 0 {
		killTree(pid)
	}
}

func (m *Manager) StartAll() {
	for _, cfg := range m.appList() {
		m.Start(cfg.ID)
	}
}

func (m *Manager) StopAll() {
	for _, cfg := range m.appList() {
		m.Stop(cfg.ID)
	}
}

// Restart stops an app and starts it again once the process is gone.
func (m *Manager) Restart(id string) {
	m.mu.Lock()
	inst := m.insts[id]
	m.mu.Unlock()
	if inst == nil {
		return
	}
	m.stopInstance(inst)
	m.restartWhenIdle(inst)
}

func (m *Manager) restartWhenIdle(inst *instance) {
	go func() {
		for i := 0; i < 200; i++ {
			m.mu.Lock()
			idle := inst.cmd == nil && !inst.launching && inst.status == StatusStopped
			gone := m.quit
			m.mu.Unlock()
			if gone {
				return
			}
			if idle {
				m.Start(inst.cfg.ID)
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
	}()
}

// StartAuto launches the apps flagged to start with RunDeck.
func (m *Manager) StartAuto() {
	for _, cfg := range m.appList() {
		if cfg.AutoStart {
			m.Start(cfg.ID)
			time.Sleep(150 * time.Millisecond)
		}
	}
}

// Add stores a new app.
func (m *Manager) Add(cfg AppConfig) error {
	normalizeApp(&cfg)
	if cfg.Exe == "" {
		return fmt.Errorf("请选择可执行文件")
	}
	m.mu.Lock()
	if len(m.order) >= 200 {
		m.mu.Unlock()
		return fmt.Errorf("应用数量过多")
	}
	if inst := m.insts[cfg.ID]; inst != nil {
		m.mu.Unlock()
		return fmt.Errorf("应用已存在")
	}
	m.cfg.Apps = append(m.cfg.Apps, &cfg)
	m.addInstance(&cfg)
	m.touch()
	m.save()
	m.mu.Unlock()
	return nil
}

// Update edits an app, restarting it if it was running.
func (m *Manager) Update(cfg AppConfig) error {
	normalizeApp(&cfg)
	m.mu.Lock()
	inst := m.insts[cfg.ID]
	if inst == nil {
		m.mu.Unlock()
		return fmt.Errorf("应用不存在")
	}
	wasRunning := inst.status.Busy() || inst.cmd != nil
	inst.cfg = cfg
	for i := range m.cfg.Apps {
		if m.cfg.Apps[i] != nil && m.cfg.Apps[i].ID == cfg.ID {
			c := cfg
			m.cfg.Apps[i] = &c
		}
	}
	inst.logs.SetFile(filepath.Join(m.store.LogDir(), logFileName(&cfg)))
	m.touch()
	m.save()
	m.mu.Unlock()
	if wasRunning {
		m.Stop(cfg.ID)
		m.mu.Lock()
		inst := m.insts[cfg.ID]
		m.mu.Unlock()
		if inst != nil {
			m.restartWhenIdle(inst)
		}
	}
	return nil
}

// Delete removes an app, stopping it first.
func (m *Manager) Delete(id string) {
	m.mu.Lock()
	inst := m.insts[id]
	if inst == nil {
		m.mu.Unlock()
		return
	}
	m.mu.Unlock()

	m.stopInstance(inst)

	m.mu.Lock()
	delete(m.insts, id)
	for i, v := range m.order {
		if v == id {
			m.order = append(m.order[:i], m.order[i+1:]...)
			break
		}
	}
	apps := m.cfg.Apps[:0]
	for _, a := range m.cfg.Apps {
		if a != nil && a.ID != id {
			apps = append(apps, a)
		}
	}
	m.cfg.Apps = apps
	m.touch()
	m.save()
	m.mu.Unlock()
	inst.logs.Close()
}

// Reorder moves an app in the list, as the table's rows are dragged.
func (m *Manager) Reorder(rows []int, to int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(rows) != 1 {
		return
	}
	from := rows[0]
	if from < 0 || from >= len(m.order) {
		return
	}
	id := m.order[from]
	rest := append(append([]string{}, m.order[:from]...), m.order[from+1:]...)
	if to > from {
		to--
	}
	if to < 0 {
		to = 0
	}
	if to > len(rest) {
		to = len(rest)
	}
	rest = append(rest[:to], append([]string{id}, rest[to:]...)...)
	m.order = rest
	m.touch()
	m.save()
}

// ApplySettings saves app-wide options and follows them in the running view.
func (m *Manager) ApplySettings(s Settings) error {
	s = mergeSettings(s)
	m.mu.Lock()
	m.cfg.Settings = s
	for _, inst := range m.insts {
		inst.logs.SetMax(s.LogLines)
	}
	m.touch()
	m.save()
	m.mu.Unlock()
	return nil
}

// LogSnapshot returns one app's recent output.
func (m *Manager) LogSnapshot(id string) (uint64, []LogEntry) {
	m.mu.Lock()
	inst := m.insts[id]
	m.mu.Unlock()
	if inst == nil {
		return 0, nil
	}
	return inst.logs.Snapshot()
}

func (m *Manager) LogFile(id string) string {
	m.mu.Lock()
	inst := m.insts[id]
	m.mu.Unlock()
	if inst == nil {
		return ""
	}
	return inst.logs.FilePath()
}

func (m *Manager) ClearLog(id string) {
	m.mu.Lock()
	inst := m.insts[id]
	m.mu.Unlock()
	if inst == nil {
		return
	}
	inst.logs.Clear()
	inst.logs.WriteLine("— log cleared —")
}

// Shutdown stops every app and waits briefly for them to go.
func (m *Manager) Shutdown() {
	m.mu.Lock()
	m.quit = true
	m.mu.Unlock()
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
	for _, inst := range m.insts {
		inst.logs.Close()
	}
	m.mu.Unlock()
}

// sortedNames is used by tests and the about box.
func (m *Manager) sortedNames() []string {
	apps := m.appList()
	sort.Slice(apps, func(i, j int) bool { return apps[i].Name < apps[j].Name })
	names := make([]string, len(apps))
	for i, a := range apps {
		names[i] = a.Name
	}
	return names
}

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

// RefreshFromDisk reloads the config when another program wrote it, and
// brings the apps in line: new ones appear, changed ones restart, removed
// ones stop. It reports whether it did anything.
func (m *Manager) RefreshFromDisk() bool {
	rev := m.store.Revision()
	m.mu.Lock()
	same := rev == m.configRev
	m.mu.Unlock()
	if same {
		return false
	}
	cfg, err := m.store.LoadError()
	if err != nil {
		// A half-written or broken file: keep running what we have, and wait
		// for the next write.
		m.mu.Lock()
		m.configRev = rev
		m.mu.Unlock()
		return false
	}
	m.reconcile(cfg)
	m.mu.Lock()
	m.configRev = rev
	m.mu.Unlock()
	return true
}

// reconcile adopts a config that came from disk.
func (m *Manager) reconcile(cfg Config) {
	var restartIDs []string
	var removed []*instance

	m.mu.Lock()
	settings := mergeSettings(cfg.Settings)
	if settings.LogLines != m.cfg.Settings.LogLines {
		for _, inst := range m.insts {
			inst.logs.SetMax(settings.LogLines)
		}
	}
	m.cfg.Settings = settings

	apps := make([]*AppConfig, 0, len(cfg.Apps))
	order := make([]string, 0, len(cfg.Apps))
	seen := make(map[string]bool, len(cfg.Apps))
	for _, a := range cfg.Apps {
		if a == nil {
			continue
		}
		c := *a
		normalizeApp(&c)
		if seen[c.ID] {
			continue
		}
		seen[c.ID] = true

		inst := m.insts[c.ID]
		if inst == nil {
			m.addInstance(&c)
		} else {
			changed := !sameAppConfig(inst.cfg, c)
			inst.cfg = c
			inst.logs.SetFile(filepath.Join(m.store.LogDir(), logFileName(&c)))
			if changed && (inst.cmd != nil || inst.status.Busy()) {
				restartIDs = append(restartIDs, c.ID)
			}
		}
		apps = append(apps, &c)
		order = append(order, c.ID)
	}

	for id, inst := range m.insts {
		if seen[id] {
			continue
		}
		removed = append(removed, inst)
		delete(m.insts, id)
	}

	m.cfg.Apps = apps
	m.order = order
	m.touch()
	m.save()
	m.mu.Unlock()

	for _, inst := range removed {
		m.stopInstance(inst)
		inst.logs.Close()
	}
	for _, id := range restartIDs {
		m.Restart(id)
	}
}

// sameAppConfig reports whether two app entries would start the same process.
func sameAppConfig(a, b AppConfig) bool {
	return a == b
}
