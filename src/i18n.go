package main

import (
	"fmt"
	"strings"
)

// Lang is the language the interface speaks.
type Lang string

const (
	LangZh Lang = "zh"
	LangEn Lang = "en"
)

func parseLang(s string) Lang {
	if strings.HasPrefix(strings.ToLower(s), "en") {
		return LangEn
	}
	return LangZh
}

// english holds the interface strings. A key is the Chinese text used in
// the code, so a missing entry falls back to Chinese instead of breaking.
var english = map[string]string{
	// Title bar, toolbar, table.
	"运行中 %d / %d": "%d of %d running",
	"运行中 %d/%d":   "%d/%d running",
	"最小化":         "Minimize",
	"最大化/还原":      "Maximize or restore",
	"关闭":          "Close",
	"切换语言":        "Switch language",
	"全部启动":        "Start all",
	"全部停止":        "Stop all",
	"＋ 新建应用":      "+ New app",
	"新建应用":        "New app",
	"编辑应用":        "Edit app",
	"搜索名称或路径…":    "Search name or path…",
	"设置":          "Settings",
	"关于":          "About",
	"应用":          "App",
	"应用列表":        "Apps",
	"状态":          "Status",
	"运行时长":        "Uptime",
	"自启":          "Autostart",
	"重启策略":        "Restart",
	"访问":          "Open",
	"操作":          "Actions",
	"启动":          "Start",
	"停止":          "Stop",
	"重启":          "Restart",
	"编辑":          "Edit",
	"删除":          "Delete",
	"打开":          "Open",
	"自动":          "Auto",
	"手动":          "Manual",

	// Status and restart policy.
	"已停止":   "Stopped",
	"启动中":   "Starting",
	"运行中":   "Running",
	"停止中":   "Stopping",
	"等待重启":  "Restarting",
	"已退出":   "Exited",
	"不重启":   "Never",
	"崩溃重启":  "On failure",
	"总是重启":  "Always",
	"崩溃后重启": "Restart on failure",

	// Empty state.
	"还没有应用": "No apps yet",
	"把 Python、Go、Node 或任意可执行文件交给 RunDeck，\n启动时不会再弹出黑色命令行窗口。": "Hand RunDeck any Python, Go, Node or plain executable:\nno black console window flashes when it starts.",
	"新建第一个应用": "Add your first app",

	// Logs.
	"日志":      "Logs",
	"日志输出":    "Log output",
	"· 未选择应用": "· no app selected",
	"%d 行":    "%d lines",
	"自动跟随":    "Follow",
	"清空":      "Clear",
	"打开日志文件":  "Open log file",
	"在上方选择一个应用查看实时日志":     "Pick an app above to see its live output",
	"暂无日志输出，启动应用后这里会实时滚动": "No output yet — start the app and lines appear here",
	"— 日志已清空": "— log cleared",

	// Footer and toasts.
	"配置：":           "Config: ",
	"关闭窗口后继续在托盘运行":  "Closing the window keeps RunDeck in the tray",
	"已启动全部应用":       "Started all apps",
	"已停止全部应用":       "Stopped all apps",
	"已在浏览器打开 ":      "Opened in the browser: ",
	"这个应用还没有填写访问地址": "This app has no URL yet",
	"已保存：":          "Saved: ",
	"已删除：":          "Deleted: ",
	"设置已保存":         "Settings saved",

	// Form.
	"应用名称":         "Name",
	"例如：领亚 OCR 服务": "e.g. GreenDesk OCR",
	"可执行文件":        "Executable",
	"浏览…":          "Browse…",
	"支持 exe、bat、cmd、ps1，也会按你的参数直接运行 Python、Node 等解释器。": "Takes exe, bat, cmd and ps1; with the right arguments it runs Python or Node too.",
	"启动参数": "Arguments",
	"工作目录（留空继承 RunDeck 目录）": "Working directory (empty: RunDeck's own)",
	"工作目录":               "Working directory",
	"环境变量（每行 KEY=VALUE）": "Environment (one KEY=VALUE per line)",
	"环境变量":               "Environment",
	"访问地址（可选，服务启动后可在列表中一键打开）": "URL (optional; opened from the list with one click)",
	"访问地址":         "URL",
	"随 RunDeck 启动": "Start with RunDeck",
	"启动 RunDeck 时自动拉起这个应用": "Launch it when RunDeck starts",
	"崩溃重启策略":               "Restart policy",
	"重启延迟（秒）":              "Restart delay (s)",
	"最多重启":                 "Max restarts",
	"最多重启（0=不限）":           "Max restarts (0 = no limit)",
	"取消":                   "Cancel",
	"保存":                   "Save",
	"请填写应用名称":              "Enter a name",
	"请选择可执行文件":             "Choose an executable",
	"选择可执行文件":              "Choose an executable",
	"选择工作目录":               "Choose a working directory",
	"所有文件":                 "All files",

	// Settings.
	"外观":   "Appearance",
	"语言":   "Language",
	"跟随系统": "System",
	"浅色":   "Light",
	"深色":   "Dark",
	"跟随系统，或固定为浅色 / 深色": "Follow the system, or pin light or dark",
	"开机自启": "Start at login",
	"随 Windows 登录静默启动，直接进入托盘":     "Starts with Windows, straight into the tray",
	"关闭窗口时最小化到托盘":                 "Close to tray",
	"关掉后点关闭按钮将退出 RunDeck 并停止所有应用": "Off: the close button quits RunDeck and stops every app",
	"启动时拉起自动启动的应用":                "Start auto-start apps with RunDeck",
	"日志保留行数":                      "Log lines kept",
	"每个应用在内存中保留的最近输出行数，同时写入日志文件":  "Recent lines kept per app in memory, also written to the log file",
	"打开配置目录":                      "Open config folder",
	"打开日志目录":                      "Open log folder",
	"开机自启设置失败：":                   "Could not change the login item: ",

	// Backups.
	"备份配置":   "Back up config",
	"还原配置":   "Restore config",
	"备份配置到文件": "Save a copy of the config",
	"从备份文件还原": "Replace the config with a backup",
	"选择配置备份":  "Choose a config backup",
	"备份失败：":   "Backup failed: ",
	"配置已备份到 ": "Config backed up to ",
	"无法读取备份：": "Could not read the backup: ",
	"还原配置？":   "Restore this backup?",
	"当前所有应用会先停止，然后替换为备份中的应用。": "Every running app stops, then the backup's apps replace the list.",
	"还原":      "Restore",
	"还原完成":    "Backup restored",

	// About.
	"常驻托盘的 Web 应用启动管理器":           "A tray-resident launcher for web apps",
	"无窗口启停 · 进程树清理 · 崩溃重启 · 实时日志": "No console windows · whole process tree · crash restart · live logs",
	"项目主页": "Project home",
	"纯 Go + MyGo 原生 UI · 无 WebView · 无 cgo": "Pure Go + MyGo native UI · no WebView · no cgo",

	// Delete.
	"删除应用？": "Delete this app?",
	"\n只会从列表中移除，不会删除磁盘上的文件。": "\nThis only removes it from the list; files on disk stay.",

	// Tray.
	"打开 RunDeck":            "Open RunDeck",
	"退出 RunDeck":            "Quit RunDeck",
	"启动 · ":                 "Start · ",
	"停止 · ":                 "Stop · ",
	"RunDeck · 运行中 %d/%d":   "RunDeck · %d/%d running",
	"RunDeck · Web 应用启动管理器": "RunDeck · web app launcher",
}

// T says a string in the interface's language.
func (a *uiApp) T(zh string) string {
	if a.lang != LangEn {
		return zh
	}
	if en, ok := english[zh]; ok {
		return en
	}
	return zh
}

// Tf is T with arguments.
func (a *uiApp) Tf(zh string, args ...any) string {
	return fmt.Sprintf(a.T(zh), args...)
}

// langIndex and langFromIndex map the settings dialog's segmented control.
func langIndex(setting string) int {
	if parseLang(setting) == LangEn {
		return 1
	}
	return 0
}

func langFromIndex(i int) string {
	if i == 1 {
		return string(LangEn)
	}
	return string(LangZh)
}

// langTag is the short name the language button shows.
func (a *uiApp) langTag() string {
	if a.lang == LangEn {
		return "EN"
	}
	return "中"
}

// statusLabel names a state in the interface's language.
func (a *uiApp) statusLabel(st Status) string {
	switch st {
	case StatusStarting:
		return a.T("启动中")
	case StatusRunning:
		return a.T("运行中")
	case StatusStopping:
		return a.T("停止中")
	case StatusRestarting:
		return a.T("等待重启")
	case StatusCrashed:
		return a.T("已退出")
	default:
		return a.T("已停止")
	}
}

// policyNames are the choices of the form's restart policy.
func (a *uiApp) policyNames() []string {
	return []string{a.T("不重启"), a.T("崩溃后重启"), a.T("总是重启")}
}

// policyName names a policy for the form.
func (a *uiApp) policyName(p RestartPolicy) string {
	switch p {
	case RestartOnFailure:
		return a.T("崩溃后重启")
	case RestartAlways:
		return a.T("总是重启")
	}
	return a.T("不重启")
}

func (a *uiApp) policyFromName(name string) RestartPolicy {
	switch name {
	case a.T("崩溃后重启"):
		return RestartOnFailure
	case a.T("总是重启"):
		return RestartAlways
	}
	return RestartNever
}

// policyLabel is the short form the table shows.
func (a *uiApp) policyLabel(cfg AppConfig) string {
	base := a.T("不重启")
	switch cfg.Policy {
	case RestartOnFailure:
		base = a.T("崩溃重启")
	case RestartAlways:
		base = a.T("总是重启")
	}
	if cfg.Policy != RestartNever && cfg.MaxRestarts > 0 {
		base += fmt.Sprintf(" ≤%d", cfg.MaxRestarts)
	}
	return base
}

// toggleLang switches between Chinese and English, and remembers it.
func (a *uiApp) toggleLang() {
	next := LangEn
	if a.lang == LangEn {
		next = LangZh
	}
	a.setLang(next)
}

func (a *uiApp) setLang(next Lang) {
	if next == a.lang && a.langSig.Peek() == next {
		return
	}
	a.lang = next
	a.langSig.Set(next)

	st := a.mgr.Settings()
	if st.Language != string(next) {
		st.Language = string(next)
		_ = a.mgr.ApplySettings(st)
	}
	// Rows carry labels built in the old language; refresh them now.
	states, running := a.mgr.Snapshot()
	a.apply(states, running, a.mgr.Version())
	a.lastTrayVer = ^uint64(0) // force the menu to be rebuilt in the new language
	a.refreshTray(states, running, a.mgr.Version())
	a.c.Toast(a.T("已保存：") + a.langTag())
}
