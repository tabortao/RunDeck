package main

import (
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// appDraft is the value the form dialog edits: what the app is, and
// whether it is new.
type appDraft struct {
	isNew bool
	cfg   AppConfig
}

func field(label string, fn func()) {
	ui.Column().Style(s.Gap(5)).Children(func() {
		ui.Text(label).Style(stFieldLabel)
		fn()
	})
}

func (a *uiApp) dialogs() {
	a.formDialog()
	a.settingsDialog()
	a.aboutDialog()
	a.deleteDialog()
	a.restoreDialog()
}

func (a *uiApp) formDialog() {
	ui.DialogFor(a.editing, func(d *appDraft, panel ui.Element) {
		panel.Style(stDialogPanel, s.MaxWidth(620))

		name := ui.NewSignal(d.cfg.Name)
		exe := ui.NewSignal(d.cfg.Exe)
		args := ui.NewSignal(d.cfg.Args)
		dir := ui.NewSignal(d.cfg.Dir)
		url := ui.NewSignal(d.cfg.URL)
		env := ui.NewSignal(d.cfg.Env)
		auto := ui.NewSignal(d.cfg.AutoStart)
		policy := ui.NewSignal(a.policyName(d.cfg.Policy))
		delay := ui.NewSignal(float64(max(d.cfg.RestartDelaySec, 1)))
		maxRestarts := ui.NewSignal(float64(d.cfg.MaxRestarts))
		errMsg := ui.NewSignal("")

		save := func() {
			cfg := d.cfg
			cfg.Name = strings.TrimSpace(name.Peek())
			cfg.Exe = strings.TrimSpace(exe.Peek())
			cfg.Args = strings.TrimSpace(args.Peek())
			cfg.Dir = strings.TrimSpace(dir.Peek())
			cfg.URL = normalizeURL(url.Peek())
			cfg.Env = env.Peek()
			cfg.AutoStart = auto.Peek()
			cfg.Policy = a.policyFromName(policy.Peek())
			cfg.RestartDelaySec = int(delay.Peek())
			cfg.MaxRestarts = int(maxRestarts.Peek())
			if cfg.Name == "" {
				errMsg.Set(a.T("请填写应用名称"))
				return
			}
			if cfg.Exe == "" {
				errMsg.Set(a.T("请选择可执行文件"))
				return
			}
			var err error
			if d.isNew {
				err = a.mgr.Add(cfg)
			} else {
				err = a.mgr.Update(cfg)
			}
			if err != nil {
				errMsg.Set(err.Error())
				return
			}
			a.c.Toast(a.T("已保存：") + cfg.Name)
			a.editing.Set(nil)
		}

		ui.Text(func() string {
			if d.isNew {
				return a.T("新建应用")
			}
			return a.T("编辑应用")
		}).Style(stTitle)

		field(a.T("应用名称"), func() {
			ui.TextInput(name).Placeholder(a.T("例如：领亚 OCR 服务")).OnSubmit(save).Label(a.T("应用名称"))
		})

		field(a.T("可执行文件"), func() {
			ui.Row().Style(stDialogRow).Children(func() {
				ui.TextInput(exe).Placeholder(`D:\app\server.exe or run.bat`).Label(a.T("可执行文件")).Style(s.Grow(1))
				ui.Button(a.T("浏览…")).Style(stSmallButton).OnClick(func() {
					paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
						Parent: a.win,
						Title:  a.T("选择可执行文件"),
						Filters: []mygo.FileFilter{
							{Name: a.T("可执行文件"), Extensions: []string{"exe", "bat", "cmd", "ps1", "py", "js"}},
							{Name: a.T("所有文件"), Extensions: []string{"*"}},
						},
					})
					if err == nil && len(paths) > 0 {
						exe.Set(paths[0])
						if name.Peek() == "" {
							base := paths[0]
							base = strings.TrimSuffix(base, ".exe")
							base = strings.TrimSuffix(base, ".bat")
							base = strings.TrimSuffix(base, ".cmd")
							if i := strings.LastIndexAny(base, `\/`); i >= 0 {
								base = base[i+1:]
							}
							name.Set(base)
						}
					}
				})
			})
			ui.Text(a.T("支持 exe、bat、cmd、ps1，也会按你的参数直接运行 Python、Node 等解释器。")).
				Style(stMuted, s.Wrap(true))
		})

		field(a.T("启动参数"), func() {
			ui.TextInput(args).Placeholder(`--port 8080 --host 127.0.0.1`).Label(a.T("启动参数"))
		})

		field(a.T("工作目录（留空继承 RunDeck 目录）"), func() {
			ui.Row().Style(stDialogRow).Children(func() {
				ui.TextInput(dir).Placeholder(`D:\app`).Label(a.T("工作目录")).Style(s.Grow(1))
				ui.Button(a.T("浏览…")).Style(stSmallButton).OnClick(func() {
					paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
						Parent:    a.win,
						Title:     a.T("选择工作目录"),
						Directory: true,
					})
					if err == nil && len(paths) > 0 {
						dir.Set(paths[0])
					}
				})
			})
		})

		field(a.T("访问地址（可选，服务启动后可在列表中一键打开）"), func() {
			ui.TextInput(url).Placeholder("http://127.0.0.1:8000").Label(a.T("访问地址"))
		})

		field(a.T("环境变量（每行 KEY=VALUE）"), func() {
			ui.TextArea(env).Placeholder("PORT=8080\nDEBUG=1").Lines(3, 6).Label(a.T("环境变量")).
				Style(s.FontSize(12))
		})

		ui.Row().Style(s.Gap(16)).Children(func() {
			ui.Column().Style(s.Gap(5), s.Width(190)).Children(func() {
				ui.Text(a.T("崩溃重启策略")).Style(stFieldLabel)
				ui.Select(policy, a.policyNames())
			})
			ui.Column().Style(s.Gap(5), s.Width(130)).Children(func() {
				ui.Text(a.T("重启延迟（秒）")).Style(stFieldLabel)
				ui.NumberInput(delay, 1, 600, 1).Label(a.T("重启延迟（秒）"))
			})
			ui.Column().Style(s.Gap(5), s.Width(150)).Children(func() {
				ui.Text(a.T("最多重启（0=不限）")).Style(stFieldLabel)
				ui.NumberInput(maxRestarts, 0, 99, 1).Label(a.T("最多重启"))
			})
		})

		ui.Row().Style(s.Align(s.Center), s.Gap(16)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text(a.T("随 RunDeck 启动")).Style(s.FontSize(12.5))
				ui.Text(a.T("启动 RunDeck 时自动拉起这个应用")).Style(stMuted)
			})
			ui.Switch(auto, "").Label(a.T("随 RunDeck 启动"))
		})

		ui.Show(func() bool { return errMsg.Get() != "" }, func() {
			ui.Text(errMsg).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
		})

		ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button(a.T("取消")).Style(stSmallButton).OnClick(func() { a.editing.Set(nil) })
			ui.PrimaryButton(a.T("保存")).Style(s.Padding(5, 16), s.FontSize(12)).OnClick(save)
		})
	})
}

// settingRow lays out one option: its name and hint on the left, its
// control on the right. The control carries no visible label of its own, so
// the name is not printed twice.
func settingRow(title, hint string, control func()) {
	ui.Row().Style(s.Align(s.Center), s.Gap(20)).Children(func() {
		ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
			ui.Text(title).Style(s.FontSize(13), s.SingleLine(true))
			if hint != "" {
				ui.Text(hint).Style(stMuted, s.Wrap(true))
			}
		})
		control()
	})
}

// toggle is a switch named by its row, for assistive technology too.
func toggle(sig *ui.Signal[bool], name string) func() {
	return func() { ui.Switch(sig, "").Label(name) }
}

func (a *uiApp) settingsDialog() {
	ui.Dialog(a.settings, func(panel ui.Element) {
		panel.Style(s.Width(560), s.Padding(24), s.Gap(16), s.Radius(16))
		st := a.mgr.Settings()
		login := ui.NewSignal(openAtLogin(st.RunAtLogin))
		closeTray := ui.NewSignal(st.CloseToTray)
		autoApps := ui.NewSignal(st.StartAutoApps)
		lines := ui.NewSignal(float64(st.LogLines))
		appearance := ui.NewSignal(appearanceIndex(st.Appearance))
		language := ui.NewSignal(langIndex(st.Language))
		errMsg := ui.NewSignal("")

		save := func() {
			next := st
			next.RunAtLogin = login.Peek()
			next.CloseToTray = closeTray.Peek()
			next.StartAutoApps = autoApps.Peek()
			next.LogLines = int(lines.Peek())
			next.Appearance = appearanceFromIndex(appearance.Peek())
			next.Language = langFromIndex(language.Peek())
			next.SplitPercent = a.split.Peek()
			if err := setOpenAtLogin(next.RunAtLogin); err != nil {
				errMsg.Set(a.T("开机自启设置失败：") + err.Error())
				return
			}
			_ = a.mgr.ApplySettings(next)
			a.appearance.Set(next.Appearance)
			a.setLang(parseLang(next.Language))
			a.closeToTray = next.CloseToTray
			a.c.Toast(a.T("设置已保存"))
			a.settings.Set(false)
		}

		ui.Text(a.T("设置")).Style(stTitle)

		settingRow(a.T("外观"), a.T("跟随系统，或固定为浅色 / 深色"), func() {
			ui.Segmented(appearance, a.T("跟随系统"), a.T("浅色"), a.T("深色")).Style(s.Width(230))
		})

		settingRow(a.T("语言"), "", func() {
			ui.Segmented(language, "中文", "English").Style(s.Width(200))
		})

		ui.Divider()

		settingRow(a.T("开机自启"), a.T("随 Windows 登录静默启动，直接进入托盘"), toggle(login, a.T("开机自启")))
		settingRow(a.T("关闭窗口时最小化到托盘"), a.T("关掉后点关闭按钮将退出 RunDeck 并停止所有应用"),
			toggle(closeTray, a.T("关闭窗口时最小化到托盘")))
		settingRow(a.T("启动时拉起自动启动的应用"), "", toggle(autoApps, a.T("启动时拉起自动启动的应用")))

		ui.Divider()

		settingRow(a.T("日志保留行数"), a.T("每个应用在内存中保留的最近输出行数，同时写入日志文件"), func() {
			ui.NumberInput(lines, 200, 20000, 100).Style(s.Width(132)).Label(a.T("日志保留行数"))
		})

		ui.Show(func() bool { return errMsg.Get() != "" }, func() {
			ui.Text(errMsg).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
		})

		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Button(a.T("打开配置目录")).Style(stSmallButton).OnClick(func() {
				a.c.OpenURL("file:///" + strings.ReplaceAll(a.mgr.store.Dir(), "\\", "/"))
			})
			ui.Button(a.T("打开日志目录")).Style(stSmallButton).OnClick(func() {
				a.c.OpenURL("file:///" + strings.ReplaceAll(a.mgr.store.LogDir(), "\\", "/"))
			})
			ui.Button(a.T("备份配置")).Style(stSmallButton).Tooltip(a.T("备份配置到文件")).
				OnClick(a.backupConfig)
			ui.Button(a.T("还原配置")).Style(stSmallButton).Tooltip(a.T("从备份文件还原")).
				OnClick(a.restoreConfig)
		})

		ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button(a.T("取消")).Style(stSmallButton).OnClick(func() { a.settings.Set(false) })
			ui.PrimaryButton(a.T("保存")).Style(s.Padding(5, 16), s.FontSize(12)).OnClick(save)
		})
	})
}

func (a *uiApp) aboutDialog() {
	ui.Dialog(a.about, func(panel ui.Element) {
		panel.Style(s.Width(430), s.Padding(28, 28, 22, 28), s.Gap(10), s.Radius(18), s.Align(s.Center),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border))

		ui.Image(a.icon).Style(s.Width(64), s.Height(64), s.Radius(16))

		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Padding(6, 0, 0, 0)).Children(func() {
			ui.Text("RunDeck").Style(s.FontSize(21), s.FontWeight(s.Bold))
			ui.Badge("v"+version).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted),
				s.Background(s.Palette.SurfacePressed))
		})

		ui.Text(a.T("常驻托盘的 Web 应用启动管理器")).Style(
			s.FontSize(12.5), s.TextAlign(s.Center), s.TextColor(s.Palette.Text))

		ui.Text(a.T("无窗口启停 · 进程树清理 · 崩溃重启 · 实时日志")).Style(
			s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))

		ui.Divider().Style(s.Margin(12, 0, 6, 0))

		ui.Text(a.T("项目主页")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		ui.Link("github.com/tabortao/RunDeck", githubURL).Style(
			s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Accent))

		ui.Text(a.T("纯 Go + MyGo 原生 UI · 无 WebView · 无 cgo")).Style(
			s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center),
			s.Margin(10, 0, 0, 0))

		ui.PrimaryButton(a.T("关闭")).Style(s.Width(120), s.Padding(6, 0), s.Margin(12, 0, 0, 0)).
			OnClick(func() { a.about.Set(false) })
	})
}

func (a *uiApp) deleteDialog() {
	ui.AlertDialog(a.delOpen,
		a.T("删除应用？"),
		func() string {
			name := ""
			if r := a.delRow.Get(); r != nil {
				name = r.name.Peek()
			}
			return name + a.T("\n只会从列表中移除，不会删除磁盘上的文件。")
		},
		ui.AlertButton{Label: a.T("取消")},
		ui.AlertButton{Label: a.T("删除"), Destructive: true, OnClick: func() {
			r := a.delRow.Peek()
			if r == nil {
				return
			}
			if a.selected.Peek() == r.id {
				a.selected.Set("")
			}
			a.mgr.Delete(r.id)
			a.c.Toast(a.T("已删除：") + r.name.Peek())
		}},
	)
}
