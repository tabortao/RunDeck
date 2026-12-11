package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// appRow is one table row: its identity, and a signal per value that
// changes while the window is open.
type appRow struct {
	id       string
	name     *ui.Signal[string]
	exe      *ui.Signal[string]
	url      *ui.Signal[string]
	status   *ui.Signal[Status]
	pid      *ui.Signal[int]
	started  *ui.Signal[time.Time]
	restarts *ui.Signal[int]
	auto     *ui.Signal[bool]
	policy   *ui.Signal[string]
	lastErr  *ui.Signal[string]

	cfg AppConfig
}

func newAppRow(cfg AppConfig) *appRow {
	return &appRow{
		id:       cfg.ID,
		name:     ui.NewSignal(cfg.Name),
		exe:      ui.NewSignal(cfg.Exe),
		url:      ui.NewSignal(cfg.URL),
		status:   ui.NewSignal(StatusStopped),
		pid:      ui.NewSignal(0),
		started:  ui.NewSignal(time.Time{}),
		restarts: ui.NewSignal(0),
		auto:     ui.NewSignal(cfg.AutoStart),
		policy:   ui.NewSignal(""),
		lastErr:  ui.NewSignal(""),
		cfg:      cfg,
	}
}

// uiApp holds the window's state: signals the elements follow, plus the
// manager the buttons act on.
type uiApp struct {
	mgr  *Manager
	win  *mygo.Window
	tray *mygo.Tray
	c    *ui.Context
	icon *ui.Bitmap

	apps    *ui.Signal[[]*appRow]
	shown   *ui.Memo[[]*appRow]
	running *ui.Signal[int]
	total   *ui.Signal[int]
	now     *ui.Signal[time.Time]
	query   *ui.Signal[string]

	selected *ui.Signal[string]
	selName  *ui.Memo[string]
	logs     *ui.Signal[[]LogEntry]
	follow   *ui.Signal[bool]

	split      *ui.Signal[float32]
	appearance *ui.Signal[string]
	langSig    *ui.Signal[Lang]
	lang       Lang
	editing    *ui.Signal[*appDraft]
	delOpen    *ui.Signal[bool]
	delRow     *ui.Signal[*appRow]
	settings   *ui.Signal[bool]
	about      *ui.Signal[bool]
	maximized  *ui.Signal[bool]
	restoreAsk *ui.Signal[bool]
	restoreCfg *ui.Signal[*Config]

	lastLogVer  uint64
	lastDisk    time.Time
	lastTrayVer uint64
	pickedOnce  bool
	quitting    bool
	closeToTray bool

	storePath string
}

func newUI(mgr *Manager) *uiApp {
	icon := appIconBitmap(64)
	a := &uiApp{
		mgr:        mgr,
		icon:       icon,
		running:    ui.NewSignal(0),
		total:      ui.NewSignal(0),
		now:        ui.NewSignal(time.Now().Truncate(time.Second)),
		query:      ui.NewSignal(""),
		selected:   ui.NewSignal(""),
		logs:       ui.NewSignalFunc([]LogEntry(nil), nil),
		follow:     ui.NewSignal(true),
		split:      ui.NewSignal(mgr.Settings().SplitPercent),
		appearance: ui.NewSignal(mgr.Settings().Appearance),
		langSig:    ui.NewSignal(parseLang(mgr.Settings().Language)),
		editing:    ui.NewSignal[*appDraft](nil),
		delOpen:    ui.NewSignal(false),
		delRow:     ui.NewSignal[*appRow](nil),
		settings:   ui.NewSignal(false),
		about:      ui.NewSignal(false),
		maximized:  ui.NewSignal(false),
		restoreAsk: ui.NewSignal(false),
		restoreCfg: ui.NewSignal[*Config](nil),
		storePath:  mgr.store.Path(),
	}
	a.apps = ui.NewSignalFunc([]*appRow(nil), sameRows)
	a.shown = ui.NewMemoFunc(func() []*appRow {
		rows := a.apps.Get()
		q := strings.ToLower(strings.TrimSpace(a.query.Get()))
		if q == "" {
			return rows
		}
		out := make([]*appRow, 0, len(rows))
		for _, r := range rows {
			if strings.Contains(strings.ToLower(r.name.Get()), q) ||
				strings.Contains(strings.ToLower(r.exe.Get()), q) {
				out = append(out, r)
			}
		}
		return out
	}, sameRows)
	a.selName = ui.NewMemoFunc(func() string {
		id := a.selected.Get()
		for _, r := range a.apps.Get() {
			if r.id == id {
				return r.name.Get()
			}
		}
		return ""
	}, nil)
	a.lang = a.langSig.Peek()
	a.closeToTray = mgr.Settings().CloseToTray
	return a
}

// view builds the window: everything inside runs once, and the signals
// above change what the elements show afterwards.
func (a *uiApp) view() {
	a.c = ui.Current()
	applyTheme(a.c, a.appearance.Peek())
	ui.Watch(a.appearance.Get, func(mode, _ string) { applyTheme(a.c, mode) })
	a.poll()

	ui.Watch(a.selected.Get, func(id, _ string) {
		a.syncLogs(id)
	})

	ui.DynamicOn(func() Lang { return a.langSig.Get() }, func(l Lang) {
		a.lang = l
		ui.Column().Style(stPage).Children(func() {
			a.titleBar()
			a.toolbar()
			ui.SplitVerticalPercent(a.split, a.tablePane, a.logPane).
				Style(s.Grow(1), s.Padding(0, 18, 0, 18))
			a.footer()
		})
		a.dialogs()
	})
}

// pickFirst chooses the first app once, so the log pane has something to
// show as the window opens. Signals are written from the pump's thread.
func (a *uiApp) pickFirst(rows []*appRow) {
	if a.pickedOnce || len(rows) == 0 || a.selected.Peek() != "" {
		return
	}
	a.pickedOnce = true
	a.selected.Set(rows[0].id)
}

// poll copies the manager's state into signals on the window's clock: no
// other goroutine touches the interface, and a Tester runs it by advancing
// its clock. A hidden window is polled once a second, which is all the tray
// needs.
func (a *uiApp) poll() {
	delay := 250 * time.Millisecond
	if a.win != nil && !a.win.IsVisible() {
		delay = time.Second
	}
	a.c.After(delay, func() {
		// Another program may have written config.json; adopt it.
		if time.Since(a.lastDisk) > 1500*time.Millisecond {
			a.lastDisk = time.Now()
			a.mgr.RefreshFromDisk()
		}
		states, running := a.mgr.Snapshot()
		ver := a.mgr.Version()
		a.apply(states, running, ver)
		a.refreshTray(states, running, ver)
		a.poll()
	})
}

// sameRows compares two snapshots by identity: the rows are the same
// objects in the same order, so nothing the table shows changed.
func sameRows(a, b []*appRow) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (a *uiApp) apply(states []AppState, running int, ver uint64) {
	rows := a.apps.Peek()
	byID := make(map[string]*appRow, len(rows))
	for _, r := range rows {
		byID[r.id] = r
	}
	next := make([]*appRow, 0, len(states))
	for _, st := range states {
		r := byID[st.Config.ID]
		if r == nil {
			r = newAppRow(st.Config)
		}
		r.cfg = st.Config
		r.name.Set(st.Config.Name)
		r.exe.Set(st.Config.Exe)
		r.url.Set(st.Config.URL)
		r.status.Set(st.Status)
		r.pid.Set(st.PID)
		r.started.Set(st.StartedAt)
		r.restarts.Set(st.Restarts)
		r.auto.Set(st.Config.AutoStart)
		r.policy.Set(a.policyLabel(st.Config))
		r.lastErr.Set(st.LastErr)
		next = append(next, r)
	}
	a.apps.Set(next)
	a.running.Set(running)
	a.total.Set(len(states))
	a.now.Set(time.Now().Truncate(time.Second))
	a.pickFirst(next)

	if id := a.selected.Peek(); id != "" && (a.win == nil || a.win.IsVisible()) {
		if v, entries := a.mgr.LogSnapshot(id); v != a.lastLogVer {
			a.lastLogVer = v
			a.logs.Set(entries)
		} else if entries != nil && len(entries) != len(a.logs.Peek()) {
			a.logs.Set(entries)
		}
	}
}

func (a *uiApp) syncLogs(id string) {
	if id == "" {
		a.lastLogVer = 0
		a.logs.Set(nil)
		return
	}
	ver, entries := a.mgr.LogSnapshot(id)
	a.lastLogVer = ver
	a.logs.Set(entries)
}

// titleBar draws the window's own title bar: the mark, the name, and the
// minimize, maximize and close buttons. Dragging it moves the window, and a
// double click maximizes, as the system's title bar does.
func (a *uiApp) titleBar() {
	ui.Row().Style(stTitleBar).DragWindow().Children(func() {
		ui.Image(a.icon).Style(s.Width(17), s.Height(17), s.Radius(5))
		ui.Text("RunDeck").Style(s.FontSize(12.5), s.FontWeight(s.Semibold))
		ui.Text("v"+version).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
		ui.Spacer()
		ui.Textf(a.T("运行中 %d / %d"), a.running, a.total).Style(
			s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Padding(0, 14, 0, 4))
		ui.ButtonBase().Label(a.T("切换语言")).Tooltip(a.T("切换语言")).Style(stLangButton).
			OnClick(a.toggleLang).Children(func() {
			ui.Icon(icoLanguage).Style(s.Width(12), s.Height(12))
			ui.Text(a.langTag()).Style(s.FontSize(10.5), s.FontWeight(s.Medium))
		})
		ui.Row().Style(s.Gap(0)).Children(a.windowButtons)
	})
}

// windowButtons are the caption buttons, laid out flush as Windows draws
// them: 46 wide, as tall as the title bar, with vector glyphs.
func (a *uiApp) windowButtons() {
	button := func(name string, onClick func(), close bool, content func()) {
		st := stWindowButton
		if close {
			st = stCloseButton
		}
		ui.ButtonBase().Label(name).Tooltip(name).Style(st).OnClick(onClick).Children(content)
	}
	glyph := func(icon *ui.SVG) func() {
		return func() { ui.Icon(icon).Style(s.Width(11), s.Height(11)) }
	}
	button(a.T("最小化"), func() { a.win.Minimize() }, false, glyph(icoMinimize))
	button(a.T("最大化/还原"), func() { a.win.ToggleMaximize() }, false, func() {
		ui.Dynamic(func() {
			if a.maximized.Get() {
				ui.Icon(icoRestore).Style(s.Width(11), s.Height(11))
				return
			}
			ui.Icon(icoMaximize).Style(s.Width(11), s.Height(11))
		})
	})
	button(a.T("关闭"), func() { a.win.Close() }, true, glyph(icoClose))
}

func (a *uiApp) toolbar() {
	ui.Row().Style(stToolbar).Children(func() {
		ui.PrimaryButton(a.T("全部启动")).Style(stSmallButton).OnClick(func() {
			a.mgr.StartAll()
			a.c.Toast(a.T("已启动全部应用"))
		})
		ui.Button(a.T("全部停止")).Style(stSmallButton).Disabled(func() bool { return a.running.Get() == 0 }).
			OnClick(func() {
				a.mgr.StopAll()
				a.c.Toast(a.T("已停止全部应用"))
			})
		ui.Button(a.T("＋ 新建应用")).Style(stSmallButton).OnClick(func() {
			a.editing.Set(&appDraft{isNew: true, cfg: AppConfig{Policy: RestartOnFailure, RestartDelaySec: 3, MaxRestarts: 5}})
		})
		ui.Spacer()
		ui.SearchField(a.query).Placeholder(a.T("搜索名称或路径…")).Style(s.Width(220))
		ui.Button(a.T("设置")).Style(stSmallButton).OnClick(func() { a.settings.Set(true) })
		ui.Button(a.T("关于")).Style(stSmallButton).OnClick(func() { a.about.Set(true) })
	})
}

func (a *uiApp) tablePane() {
	ui.Box().Style(stCard, s.Grow(1), s.Padding(4)).Children(func() {
		ui.Show(func() bool { return len(a.apps.Get()) == 0 }, a.emptyApps, a.table)
	})
}

func (a *uiApp) emptyApps() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(10), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Text(a.T("还没有应用")).Style(s.FontSize(16), s.FontWeight(s.Semibold))
		ui.Text("把 Python、Go、Node 或任意可执行文件交给 RunDeck，\n启动时不会再弹出黑色命令行窗口。").
			Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center), s.LineHeight(1.5))
		ui.PrimaryButton(a.T("新建第一个应用")).Style(s.Padding(6, 16)).OnClick(func() {
			a.editing.Set(&appDraft{isNew: true, cfg: AppConfig{Policy: RestartOnFailure, RestartDelaySec: 3, MaxRestarts: 5}})
		})
	})
}

func (a *uiApp) table() {
	cols := []ui.TableColumn{
		{Title: a.T("应用"), MinWidth: 220},
		{Title: a.T("状态"), Width: 96},
		{Title: "PID", Width: 76, Align: s.End},
		{Title: a.T("运行时长"), Width: 96, Align: s.End},
		{Title: a.T("自启"), Width: 80},
		{Title: a.T("重启策略"), Width: 120},
		{Title: a.T("访问"), Width: 78},
		{Title: a.T("操作"), Width: 286},
	}
	tbl := ui.Table(a.shown, func(r *appRow) string { return r.id }, cols, a.cell).
		RowHeight(48).
		Select(a.selected).
		RowLabel(func(r *appRow) string { return r.name.Peek() }).
		OnActivate(func(r *appRow) { a.toggle(r) }).
		Label(a.T("应用列表")).
		Style(s.Grow(1))
	// Chosen rows get a quiet tint instead of a solid accent fill, so the
	// row's text stays readable in both themes.
	tbl.Rows.SelectionColor(s.Palette.Selection)
}

func (a *uiApp) cell(r *appRow, col int) {
	switch col {
	case 0:
		ui.Column().Style(s.Gap(1), s.Justify(s.Center)).Children(func() {
			ui.Text(r.name).Style(s.FontSize(13), s.FontWeight(s.Medium), s.SingleLine(true))
			ui.Text(r.exe).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
	case 1:
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(func() s.Color {
				return statusColor(r.status.Get())
			}))
			ui.Text(func() string { return a.statusLabel(r.status.Get()) }).Style(
				s.FontSize(12),
				s.TextColor(func() s.Color {
					if r.status.Get() == StatusStopped {
						return s.Palette.TextMuted
					}
					return statusColor(r.status.Get())
				}))
		})
	case 2:
		ui.Text(func() string {
			if pid := r.pid.Get(); pid > 0 {
				return fmt.Sprint(pid)
			}
			return "—"
		}).Style(s.FontSize(12), s.Font("Consolas"), s.TextColor(s.Palette.TextMuted))
	case 3:
		ui.Text(func() string { return uptime(r, a.now.Get()) }).Style(
			s.FontSize(12), s.Font("Consolas"), s.TextColor(s.Palette.TextMuted))
	case 4:
		ui.Text(func() string {
			if r.auto.Get() {
				return a.T("自动")
			}
			return a.T("手动")
		}).Style(s.FontSize(12), s.TextColor(func() s.Color {
			if r.auto.Get() {
				return s.Palette.Text
			}
			return s.Palette.TextMuted
		}))
	case 5:
		ui.Text(r.policy).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	case 6:
		ui.Button(a.T("打开")).Style(stTinyButton).
			Disabled(func() bool { return r.url.Get() == "" || !r.status.Get().Busy() }).
			OnClick(func() { a.openURL(r.url.Peek()) })
	case 7:
		ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
			busy := func() bool { return r.status.Get().Busy() }
			ui.Button(func() string {
				if busy() {
					return a.T("停止")
				}
				return a.T("启动")
			}).Style(stTinyButton).OnClick(func() { a.toggle(r) })
			ui.Button(a.T("重启")).Style(stTinyButton).Disabled(func() bool { return !busy() }).
				OnClick(func() { a.mgr.Restart(r.id) })
			ui.Button(a.T("编辑")).Style(stTinyButton).OnClick(func() { a.edit(r) })
			ui.Button(a.T("删除")).Style(stTinyButton, s.TextColor(s.Palette.Danger)).OnClick(func() {
				a.delRow.Set(r)
				a.delOpen.Set(true)
			})
		})
	}
}

func uptime(r *appRow, now time.Time) string {
	st := r.started.Get()
	if r.status.Peek() == StatusStopped || st.IsZero() {
		return "—"
	}
	d := now.Sub(st)
	if d < 0 {
		d = 0
	}
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	sec := int(d.Seconds()) % 60
	return fmt.Sprintf("%02d:%02d:%02d", h, m, sec)
}

// openURL opens an app's page in the default browser.
func (a *uiApp) openURL(raw string) {
	url := normalizeURL(raw)
	if url == "" {
		a.c.Toast(a.T("这个应用还没有填写访问地址"))
		return
	}
	a.c.OpenURL(url)
	a.c.Toast(a.T("已在浏览器打开 ") + url)
}

func (a *uiApp) toggle(r *appRow) {
	if r.status.Peek().Busy() {
		a.mgr.Stop(r.id)
		return
	}
	a.mgr.Start(r.id)
}

func (a *uiApp) edit(r *appRow) {
	a.editing.Set(&appDraft{cfg: r.cfg})
}

func (a *uiApp) logPane() {
	ui.Column().Style(stCard, s.Grow(1)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Padding(8, 12, 8, 12)).Children(func() {
			ui.Text(a.T("日志")).Style(s.FontSize(13), s.FontWeight(s.Semibold))
			ui.Text(func() string {
				if name := a.selName.Get(); name != "" {
					return "· " + name
				}
				return a.T("· 未选择应用")
			}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			ui.Badge(func() string { return a.Tf("%d 行", len(a.logs.Get())) }).
				Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
			ui.Spacer()
			ui.Switch(a.follow, a.T("自动跟随"))
			ui.Button(a.T("清空")).Style(stTinyButton).Disabled(func() bool { return a.selected.Get() == "" }).
				OnClick(func() {
					if id := a.selected.Peek(); id != "" {
						a.mgr.ClearLog(id)
						a.syncLogs(id)
					}
				})
			ui.Button(a.T("打开日志文件")).Style(stTinyButton).Disabled(func() bool { return a.selected.Get() == "" }).
				OnClick(func() {
					if p := a.mgr.LogFile(a.selected.Peek()); p != "" {
						a.c.OpenURL("file:///" + strings.ReplaceAll(p, "\\", "/"))
					}
				})
		})
		ui.Divider()
		ui.Show(func() bool { return len(a.logs.Get()) == 0 }, a.emptyLogs, a.logList)
	})
}

func (a *uiApp) emptyLogs() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(6), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Text(func() string {
			if a.selected.Get() == "" {
				return a.T("在上方选择一个应用查看实时日志")
			}
			return a.T("暂无日志输出，启动应用后这里会实时滚动")
		}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}

func (a *uiApp) logList() {
	ui.DynamicOn(func() bool { return a.follow.Get() }, func(follow bool) {
		l := ui.List(a.logs, func(e LogEntry) uint64 { return e.Seq }, func(e LogEntry, _ ui.ListRow) {
			ui.Text(e.Text).Style(
				s.Font("Consolas"),
				s.FontSize(12),
				s.SingleLine(true),
				s.TextColor(logColor(e.Text)),
			)
		}).RowHeight(21).Label(a.T("日志输出")).Style(s.Grow(1), s.Padding(4, 10))
		if follow {
			l.FollowEnd()
		}
	})
}

func logColor(line string) s.Color {
	lower := strings.ToLower(line)
	switch {
	case strings.Contains(line, "✖") || strings.Contains(line, "错误"),
		strings.Contains(lower, "error"), strings.Contains(lower, "failed"),
		strings.Contains(lower, "panic"), strings.Contains(lower, "fatal"):
		return s.Palette.Danger
	case strings.Contains(lower, "warn"), strings.Contains(line, "警告"):
		return s.Palette.Warning
	case strings.Contains(line, "▶"):
		return s.Palette.Success
	case strings.Contains(line, "— log cleared") || strings.Contains(line, "— 日志已清空"):
		return s.Palette.TextMuted
	}
	return s.Palette.Text
}

func statusColor(st Status) s.Color {
	switch st {
	case StatusRunning:
		return s.Palette.Success
	case StatusStarting, StatusRestarting, StatusStopping:
		return s.Palette.Warning
	case StatusCrashed:
		return s.Palette.Danger
	}
	return s.Palette.TextMuted
}

func (a *uiApp) footer() {
	ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Padding(6, 20, 8, 20)).Children(func() {
		ui.Text(a.T("配置：")+a.storePath).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		ui.Spacer()
		ui.Text(a.T("关闭窗口后继续在托盘运行")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	})
}

// refreshTray rebuilds the tray menu only when the manager's state moved.
func (a *uiApp) refreshTray(states []AppState, running int, ver uint64) {
	if a.tray == nil || ver == a.lastTrayVer {
		return
	}
	a.lastTrayVer = ver
	a.tray.SetMenu(a.trayMenu(states))
	a.tray.SetToolTip(a.Tf("RunDeck · 运行中 %d/%d", running, len(states)))
}

// saveLayout keeps the table/log split where the user left it.
func (a *uiApp) saveLayout() {
	st := a.mgr.Settings()
	if p := a.split.Peek(); p > 0 && p != st.SplitPercent {
		st.SplitPercent = p
		_ = a.mgr.ApplySettings(st)
	}
}
