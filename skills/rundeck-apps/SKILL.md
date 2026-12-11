---
name: rundeck-apps
description: "RunDeck（Windows 托盘 Web 应用启动器）的应用条目管理：查看/添加/删除被 RunDeck 管理的应用，解释配置字段、重启策略、日志与构建约定。触发词：加进 RunDeck、启动器里加一个、RunDeck 里有哪些应用、从 RunDeck 移除、这个项目怎么用 RunDeck 跑、给 RunDeck 加项目。Manage the apps RunDeck (a tray launcher for web apps on Windows) starts: list, add, remove, plus its config schema, log locations and build rules."
description_zh: "在 RunDeck 里添加/查看/删除被管理的 Web 应用"
description_en: "Add, list and remove the web apps RunDeck manages"
version: 1.0.0
allowed-tools:
  - Bash
  - Read
  - Write
  - Edit
agent_created: true
display_name: "RunDeck 应用条目"
display_name_en: "RunDeck apps"
visibility: "public"
---

# RunDeck 应用条目管理

RunDeck 是常驻 Windows 托盘的 **Web 应用启动管理器**：不弹黑框、连整棵进程树一起收、写日志、崩了按策略重启。
本技能负责读写它的应用清单，让任何项目都能被一句话“加进 RunDeck”。

## 什么时候用它

- 用户说「把 XX 项目加进 RunDeck / 启动器 / 托盘」，或「这个服务以后用 RunDeck 跑」
- 用户问「RunDeck 里现在有哪些应用 / 分别什么端口 / 有没有开机自启」
- 用户要「从 RunDeck 里去掉 XX」
- 需要了解 RunDeck 的配置结构、日志位置、构建与版本约定（读项目代码时）

## 关键路径

| 东西 | 位置 |
| --- | --- |
| 配置 | `%APPDATA%\RunDeck\config.json`（设 `RUNDECK_HOME` 时是 `%RUNDECK_HOME%\RunDeck\config.json`） |
| 日志 | `%APPDATA%\RunDeck\logs\<应用名>-<id前6>.log`，超过 4 MB 轮转为 `.log.1` |
| 程序 | `D:\Code\Go\RunDeck\dist\RunDeck.exe`（GUI，无控制台，常驻托盘） |
| 源码 | `D:\Code\Go\RunDeck\src\`（package main），图标在 `internal/icon`，安装包在 `installer/` |
| 技能脚本 | `C:\Users\yaole\.workbuddy\skills\rundeck-apps\scripts\apps.py` |

**RunDeck 正在运行时也会热加载**：`config.json` 被外部改写后约 1.5–2 秒自动生效（新应用出现在列表里、状态「已停止」）。所以不需要关掉它，也不要让用户重启。

## 用脚本操作（首选）

```bash
PY="C:/Users/yaole/.workbuddy/binaries/python/versions/3.13.12/python.exe"
APPS="C:/Users/yaole/.workbuddy/skills/rundeck-apps/scripts/apps.py"

# 看清单
"$PY" "$APPS" list
"$PY" "$APPS" list --json

# 添加
"$PY" "$APPS" add \
  --name "GreenDesk" \
  --exe "D:/Code/Python/GreenDesk/.venv/Scripts/python.exe" \
  --args "-m backend.app.cli serve" \
  --dir "D:/Code/Python/GreenDesk" \
  --url "127.0.0.1:8000" \
  --auto --policy on-failure --delay 3 --max 5

# 删除 / 查看单条
"$PY" "$APPS" remove --name "GreenDesk"
"$PY" "$APPS" show --id 1a2b3c4d
```

**Git Bash 的路径转换**：以 `/` 开头的参数会被 MSYS 当成路径（`--args "/c exit 0"` 会变成 `F:/…/PortableGit/c exit 0`）。
遇到这类参数，前面加环境变量 `MSYS2_ARG_CONV_EXCL='*'`，或写成 `--args="//c exit 0"`。

脚本会：校验 exe 是否存在（除非 `--allow-missing`）、`--url` 自动补 `http://`、`--env` 用 `;` 分隔的 `KEY=VALUE`、
生成 8 位十六进制 id、写前把旧文件备份成 `config.json.bak`、原子替换写入。

## 选 exe 的经验（很重要）

- **Python**：用项目自己的 `\.venv\Scripts\python.exe` + `-m 模块`，不要走 `start.bat`（bat 里有 `pause`、还多一层 cmd，日志也乱）。
- **Node/Vite**：`node.exe` 或项目里的 `vite.cmd` 绝对路径，参数写 `--port 5199 --strictPort`。
- **Go/Rust**：直接编译产物；不要指向 `go run`（会多一层进程）。
- **.bat/.cmd/.ps1** 也能加：RunDeck 会用 cmd / PowerShell 包一层且**不弹窗**，但日志里会有 cmd 的回显噪声。
- 工作目录 `--dir` 一定要给对，很多服务按相对路径读 `config/`、`data/`。
- 只要服务会监听端口，就填 `--url`：运行时表格里的「打开」能一键开浏览器。

## 字段（config.json 里的 app 对象）

```json
{
  "id": "1a2b3c4d",
  "name": "GreenDesk",
  "exe": "D:\\Code\\Python\\GreenDesk\\.venv\\Scripts\\python.exe",
  "args": "-m backend.app.cli serve",
  "dir": "D:\\Code\\Python\\GreenDesk",
  "url": "http://127.0.0.1:8000",
  "env": "APP_ENV=dev",
  "autoStart": true,
  "restartPolicy": "on-failure",
  "restartDelaySec": 3,
  "maxRestarts": 5
}
```

- `restartPolicy`：`never` 不重启 / `on-failure` 崩溃后重启 / `always` 总是重启（退出代码 0 也重启）。
- `maxRestarts`：0 表示不限；达到上限后状态变为「已退出」。
- `env`：多行 `KEY=VALUE`，追加在系统环境变量之后。
- `settings`：`appearance`（system/light/dark）、`language`（zh/en）、`runAtLogin`、`closeToTray`、`startAutoApps`、`logLines`、`splitPercent`。改这些也可以，但更推荐让用户在界面里改。

## 生效与验证

1. 运行中的 RunDeck：等 2 秒，界面列表会出现新条目（已停止）。要让用户点「启动」，或托盘右键 →「启动 · 名字」。
2. 没在运行：写文件即完成，下次启动生效。
3. 验证服务：`curl -s -o /dev/null -w "%{http_code}" http://127.0.0.1:8000/`，或看日志：
   `tail -n 30 "$APPDATA/RunDeck/logs/GreenDesk-1a2b3c.log"`。
4. 端口冲突时日志里会有 `address already in use`，先确认是不是旧进程还占着 8000。

## 维护约定（改这个项目本身时）

- 构建：`.\build.ps1`（exe）、`-Installer`（MSI）、`-All`（exe+MSI+demo）。产物只在 `dist\`。
- **不要**用 `go build ./src` 做检查——它会在根目录生成 `src.exe`；用 `go build -o %TEMP%\x.exe ./src`。
- 测试：`dev\test.ps1`（= `go test ./src`）。
- 版本与更新记录见 `docs/ChangeLog.md`：语义化版本 `MAJOR.MINOR.PATCH`，日常改动先写 `[Unreleased]`，
  发布时才整体移到版本小节并加日期；条目按 Added/Changed/Deprecated/Removed/Fixed/Security 分类，一句话一条。
- 不要顺手升版本号，也不要提交 git（除非用户明确要求）。
