package main

import (
	"os"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// backupConfig writes a copy of config.json where the user asks.
func (a *uiApp) backupConfig() {
	name := "RunDeck-backup-" + time.Now().Format("20060102-1504") + ".json"
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      a.win,
		Title:       a.T("备份配置"),
		DefaultPath: name,
		Filters:     []mygo.FileFilter{{Name: "JSON", Extensions: []string{"json"}}},
	})
	if err != nil || path == "" {
		return
	}
	if !strings.HasSuffix(strings.ToLower(path), ".json") {
		path += ".json"
	}
	if err := a.mgr.store.Export(path); err != nil {
		a.c.Toast(a.T("备份失败：") + err.Error())
		return
	}
	a.c.Toast(a.T("配置已备份到 ") + path)
}

// restoreConfig reads a backup and asks before replacing everything.
func (a *uiApp) restoreConfig() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: a.win,
		Title:  a.T("选择配置备份"),
		Filters: []mygo.FileFilter{
			{Name: "JSON", Extensions: []string{"json"}},
			{Name: a.T("所有文件"), Extensions: []string{"*"}},
		},
	})
	if err != nil || len(paths) == 0 {
		return
	}
	data, err := os.ReadFile(paths[0])
	if err != nil {
		a.c.Toast(a.T("无法读取备份：") + err.Error())
		return
	}
	cfg, err := DecodeConfig(data)
	if err != nil {
		a.c.Toast(a.T("无法读取备份：") + err.Error())
		return
	}
	a.restoreCfg.Set(&cfg)
	a.restoreAsk.Set(true)
}

// applyRestore swaps the backup in, then lets the view follow it.
func (a *uiApp) applyRestore() {
	cfg := a.restoreCfg.Peek()
	if cfg == nil {
		return
	}
	if err := a.mgr.Import(*cfg); err != nil {
		a.c.Toast(a.T("无法读取备份：") + err.Error())
		return
	}

	st := a.mgr.Settings()
	a.appearance.Set(st.Appearance)
	a.split.Set(st.SplitPercent)
	a.selected.Set("")
	a.pickedOnce = false
	a.setLang(parseLang(st.Language))
	a.c.Toast(a.T("还原完成"))
}

func (a *uiApp) restoreDialog() {
	ui.AlertDialog(a.restoreAsk,
		a.T("还原配置？"),
		a.T("当前所有应用会先停止，然后替换为备份中的应用。"),
		ui.AlertButton{Label: a.T("取消")},
		ui.AlertButton{Label: a.T("还原"), OnClick: a.applyRestore},
	)
}
