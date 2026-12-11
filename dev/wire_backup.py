p = 'src/i18n.go'
s = open(p, encoding='utf-8').read()
s = s.replace('''	// About.''', '''	// Backups.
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

	// About.''')
open(p, 'w', encoding='utf-8').write(s)

p = 'src/view.go'
s = open(p, encoding='utf-8').read()
s = s.replace('\tmaximized  *ui.Signal[bool]', '\tmaximized  *ui.Signal[bool]\n\trestoreAsk *ui.Signal[bool]\n\trestoreCfg *ui.Signal[*Config]')
s = s.replace('\t\tmaximized:  ui.NewSignal(false),', '\t\tmaximized:  ui.NewSignal(false),\n\t\trestoreAsk: ui.NewSignal(false),\n\t\trestoreCfg: ui.NewSignal[*Config](nil),')
open(p, 'w', encoding='utf-8').write(s)

p = 'src/dialogs.go'
s = open(p, encoding='utf-8').read()
s = s.replace('''			ui.Button(a.T("打开日志目录")).Style(stSmallButton).OnClick(func() {
				a.c.OpenURL("file:///" + strings.ReplaceAll(a.mgr.store.LogDir(), "\\\\", "/"))
			})''', '''			ui.Button(a.T("打开日志目录")).Style(stSmallButton).OnClick(func() {
				a.c.OpenURL("file:///" + strings.ReplaceAll(a.mgr.store.LogDir(), "\\\\", "/"))
			})
			ui.Button(a.T("备份配置")).Style(stSmallButton).Tooltip(a.T("备份配置到文件")).
				OnClick(a.backupConfig)
			ui.Button(a.T("还原配置")).Style(stSmallButton).Tooltip(a.T("从备份文件还原")).
				OnClick(a.restoreConfig)''')
s = s.replace('''	a.dialogs()
}''', '''	a.dialogs()
}''')
open(p, 'w', encoding='utf-8').write(s)
print('wired')
