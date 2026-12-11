# RunDeck

**简体中文** | [English](README.md)

常驻 Windows 系统托盘的 **Web 应用启动管理器**。纯 Go + [MyGo](https://mygo.egoist.dev) 原生 UI（Direct3D 绘制，无 WebView、无前端构建、无 cgo），单个 exe。

解决的问题：本机一堆 Python / Go / Node / 任意可执行文件写的 Web 应用，平时靠点 bat 启动，每次弹出黑色 cmd 窗口，启停分散、状态看不见、崩了没人管。

![RunDeck 中文界面](docs/images/UI-zh.webp)

项目主页：<https://github.com/tabortao/RunDeck> · 更新记录：[docs/ChangeLog.md](docs/ChangeLog.md)

## 功能

- **无窗口启停**：子进程用 `CREATE_NO_WINDOW` 启动，全程不弹控制台；`.bat/.cmd/.ps1` 自动包一层解释器，同样没有黑框。
- **整棵进程树清理**：每个应用放进独立的 Windows Job 对象（`KILL_ON_JOB_CLOSE`），停止时连子进程、孙进程一起收掉；RunDeck 自己崩了也不会留下孤儿进程。
- **自绘标题栏**：无系统边框，标题栏与最小化 / 最大化 / 关闭按钮都是原生 UI 画的。按钮按 Windows 11 规范：46px 宽、占满标题栏高度、10–11px 矢量字形、关闭悬停 `#C42B1C` 红底白字；拖动、双击最大化照旧，阴影、圆角和边缘缩放都保留。
- **托盘常驻**：关闭按钮 = 最小化到托盘；**左键单击托盘图标直接唤出窗口**，右键出菜单（全部启动 / 全部停止 / 单个应用启停）；单实例运行，重复启动会把已有窗口唤到前台。
- **开机自启**：设置里打开后写入当前用户的 Run 启动项，登录后静默进托盘，并自动拉起标记了「随 RunDeck 启动」的应用。
- **状态与日志**：表格显示状态、PID、运行时长、自启、重启策略；日志面板按行实时追加、自动跟随最新输出。ANSI 颜色码已剥离、进度行（`\r`）原地刷新，**GBK（cp936）输出按行转成 UTF-8**，中文日志不再乱码；旧的乱码日志在首次写入时自动轮转为 `.log.1`。
- **访问地址**：给应用填一个 URL，运行中可在表格里一键用默认浏览器打开该项目页面。
- **崩溃重启**：不重启 / 崩溃后重启 / 总是重启，可设重启延迟与最多重启次数。
- **配置备份 / 还原**：设置里把 `config.json` 备份到任意位置，也能从备份还原；还原前会先停止所有应用，再整表替换。
- **中英双语**：标题栏右上角的地球图标一键切换中文 / English，选择会保存；也可以在设置里切换。
- **外观**：浅色 / 深色 / 跟随系统三套主题；设置页每行「标题 + 说明 + 控件」；选中行用柔和底色，两种主题下文字都清楚。
- **关于页**：图标、版本、一句话定位与项目主页链接，不再显示配置文件、日志目录等实现细节。

## 构建

```powershell
.\build.ps1              # dist\RunDeck.exe（无控制台，带图标与版本信息）
.\build.ps1 -Installer   # 另外生成 dist\RunDeck-<版本>-x64.msi（当前用户安装，免管理员）
.\build.ps1 -Console     # 调试版，保留控制台看 panic
.\build.ps1 -TestApps    # 顺便编译演示程序到 dev\bin\
.\build.ps1 -All         # 以上全部
```

产物只在 `dist\` 里；`installer\obj\` 是 WiX 中间文件，都在 `.gitignore` 内。

依赖：

- Go 1.27+（`build.ps1` 里 `GOTOOLCHAIN=go1.27.4`，本机 1.27.4 安装不完整时会自动取官方工具链）
- [WiX Toolset 3.14](https://wixtoolset.org/)（默认找 `D:\Code-E\WixTools314`，仅打包 MSI 需要；`light` 用 `-sval` 跳过依赖 Windows Installer 服务的 ICE 校验）
- `go-winres`（`go install github.com/tc-hib/go-winres@latest`，生成 exe 图标与版本资源的 `.syso`；缺失时 `build.ps1` 会自动重新生成）

开发时：`go run ./src`，测试 `dev\test.ps1`。

## 新建一个应用

点「＋ 新建应用」，填写：

| 字段 | 说明 |
| --- | --- |
| 应用名称 | 列表显示的名字 |
| 可执行文件 | exe 路径；也可以是 `.bat` / `.cmd` / `.ps1`，RunDeck 会自动用 cmd / PowerShell 执行且不弹窗 |
| 启动参数 | 如 `-m backend.app.cli serve` 或 `--port 8080`，支持引号 |
| 工作目录 | 留空则继承 RunDeck 所在目录 |
| 访问地址 | 服务启动后可一键在浏览器打开，如 `http://127.0.0.1:8000`，可省略 `http://` |
| 环境变量 | 每行一个 `KEY=VALUE`，会追加到系统环境变量之后 |
| 随 RunDeck 启动 | 开机自启 / 启动 RunDeck 时自动拉起 |
| 崩溃重启策略 | 不重启 / 崩溃后重启 / 总是重启，附重启延迟与次数上限 |

示例（本机 GreenDesk）：

```
可执行文件  D:\Code\Python\GreenDesk\.venv\Scripts\python.exe
启动参数    -m backend.app.cli serve
工作目录    D:\Code\Python\GreenDesk
访问地址    http://127.0.0.1:8000
```

直接用虚拟环境里的 `python.exe`，比走 `start.bat` 更干净：没有 cmd 中间层，也没有 `pause` 卡住。

## 数据与日志

- 配置：`%APPDATA%\RunDeck\config.json`（可用环境变量 `RUNDECK_HOME` 改根目录，便于做便携版）
- 日志：`%APPDATA%\RunDeck\logs\<应用名>-<id>.log`，单文件超过 4 MB 自动轮转为 `.log.1`
- 内存里每个应用保留最近 N 行（设置里可调，默认 2000 行）

## 目录结构

```
src/                 程序源码（package main）
  main.go            入口：单实例、窗口、托盘、开机自启、退出
  config.go          配置结构、JSON 读写、参数拆分、URL 归一化
  manager.go         应用生命周期：启动、停止、重启、快照、持久化
  proc_windows.go    Windows 进程启动（无窗口）、Job 对象、进程树清理
  logbuf.go          环形日志缓冲、ANSI 清理、进度行覆盖、GBK 解码、落盘
  i18n.go            中英文案与语言切换
  theme.go           浅色 / 深色主题与切换
  styles.go          共享样式（含标题栏、窗口按钮、语言按钮）
  view.go            主界面：标题栏、工具栏、应用表格、日志面板
  dialogs.go         新建/编辑表单、设置、关于、删除确认
  tray.go            托盘菜单
internal/icon/       图标绘制（托盘模板图、exe 图标、ICO 打包）
assets/              rundeck.ico、icon.png（由 dev/icongen 生成）
installer/           RunDeck.wxs、build-msi.ps1（WiX MSI）
dev/                 演示程序、图标生成、内存基线、裁图与测试脚本
dist/                产物（exe / msi，已忽略）
```

## 性能

本机（Windows 11，1180×820 窗口）实测：

| 指标 | 数值 |
| --- | --- |
| 空闲 CPU | 0.2%–0.4%（12 秒平均） |
| 工作集内存 | 约 80 MB；MyGo 空窗口基线 76 MB，RunDeck 自身约 5 MB |
| 启动到窗口出现 | 约 0.18 s |
| exe 体积 | 14 MB（`-s -w`）；MSI 6 MB |

做法：状态轮询走窗口自己的时钟（`Context.After`），不跨线程写信号；应用列表按对象身份比较，状态没变就不唤醒表格；日志只在版本号变化时复制快照，窗口隐藏时降为 1 秒轮询并停止扫描日志；托盘菜单只在状态真正变化时重建。

## 测试

```powershell
dev\test.ps1            # 或：go test ./src
```

覆盖：日志缓冲（分行、ANSI、进度行、容量、序列号、GBK 解码）、进程启停与进程树清理、崩溃重启与次数上限、配置持久化与排序、界面渲染（浅色 / 深色 / 英文离屏快照）、语言切换。

## 说明

- 停止是**强制结束进程树**（无控制台进程收不到 Ctrl+C），需要优雅退出的服务请在自身实现里处理。
- MSI 为当前用户安装（`%LOCALAPPDATA%\Programs\RunDeck`），不需要管理员；开机自启由应用内设置管理，安装包不写启动项。
- 卸载或升级前请先从托盘退出 RunDeck，否则文件被占用会让安装程序要求重启。
