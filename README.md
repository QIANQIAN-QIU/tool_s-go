# Flutter 工具箱 · tool_s（Go 版）

基于 **Go 1.26 + Wails v2 + WebView2** 的 Windows 桌面应用，用于管理 Flutter 项目：构建 APK / Windows、创建项目与平台、运行调试、版本号管理、窗口标题 / APK 名称 / 应用图标 / 字体 / Gradle 源配置，以及向终端进程写入文本。

本项目使用 Go 与 Wails 原生开发，前端为纯静态 HTML / CSS / JS，无 npm 构建步骤。

---

## 下载预编译程序

[GitHub Releases](https://github.com/QIANQIAN-QIU/tool_s-go/releases) 提供 Windows x64 单文件程序：

- **`FlutterToolbox.exe`**：下载后双击直接运行（依赖系统 WebView2 Runtime，Windows 10/11 一般已内置）。

---

## 核心功能

- **项目管理**：选择 `pubspec.yaml` 后读取项目名、路径、版本号，并识别项目是否包含 Android / Windows 平台。
- **构建 Android APK**：版本号进位（patch + 1，满 10 进 minor，满 10 进 major），执行 `flutter build apk --split-per-abi --target-platform android-arm64`，成功后把产物重命名为 `v主.次.修-APK名称.apk` 并打开输出目录。
- **构建 Windows**：执行 `flutter build windows --release`，把 `Release` 目录重命名为 `v主.次.修_窗口标题` 并打开输出目录。
- **创建项目**：选择目录、输入仅英文小写的项目名、勾选平台（不选则创建全部平台），执行 `flutter create`。
- **运行 / 平台**：运行 Android（自动扫描并选择安卓设备）、运行 Windows（`--profile`）、为现有项目创建 Android / Windows 平台（平台目录已存在时确认是否继续）。
- **常用命令**：`flutter clean`、`flutter pub upgrade`、终止 ADB（`taskkill /f /im adb.exe`）、终止当前进程（结束进程树并清理 `java.exe` / `gradle.exe`）。
- **版本管理**：增加构建号（build + 1），实时更新顶部的版本号显示。
- **配置修改**：
  - Windows 窗口标题：修改 `windows/runner/main.cpp` 的 `window.Create(L"...")`，并确保 `CMakeLists.txt` 启用 `/utf-8`。
  - APK 名称：修改 `AndroidManifest.xml` 的 `android:label`。
  - 应用图标：写入 `flutter_launcher_icons` 配置、复制图标到 `assets/icon.png`，自动补齐依赖并执行 `flutter pub get` 与 `dart run flutter_launcher_icons`。
  - 字体设置：复制字体到 `assets/`，写入 `pubspec.yaml` 字体配置，并按「仅安卓 / 仅Windows / 全设置」修改 `lib/main.dart`。
  - Gradle 换源：修改 `android/gradle/wrapper/gradle-wrapper.properties` 的 `distributionUrl`。
- **控制台写入**：列出 `tasklist` 中的终端类进程（cmd / PowerShell / bash / node / python 等），支持「输入模式（模拟按键）」与「显示模式（WriteConsoleW）」，可自动追加回车。
- **日志控制台**：实时输出命令与结果，按错误 / 警告 / 标题 / 命令 / 成功着色；支持复制全部与清空。

---

## 从源码构建

环境要求：Go 1.26+、Wails CLI v2.17.5、WebView2 Runtime（Windows 10/11 一般已内置）。

```powershell
# 安装 Wails CLI（已安装可跳过）
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 在项目根目录执行
wails build -s
```

产物：`build/bin/FlutterToolbox.exe`。

前端为纯静态 HTML / CSS / JS，直接调用 Wails 注入的 `window.go.main.App`，无需 npm 安装或打包。

---

## 测试

```powershell
go test -tags desktop,production ./...
```

覆盖：

- 版本号读取 / 进位 / 增加构建号 / 写回与项目名读取。
- Android 清单 `android:label` 与 `gradle-wrapper.properties` 读写（保留 CRLF）。
- Windows 窗口标题、CMakeLists UTF-8 支持、启动图标配置读写与依赖补齐。
- 字体配置读取、复制到 `assets`、`pubspec.yaml` 写入与 `lib/main.dart` 三种范围切换。
- 命令执行、输出过滤（镜像提示）、Flutter 设备 JSON 提取与安卓设备过滤。
- 控制台写入的 Win32 结构体大小、CSV 解析、无效 PID 错误处理。
- App 级配置流程（版本、窗口标题、APK 名称、Gradle 源、字体）。

---

## 目录结构

```
tool_s/
├── main.go                    # Wails 入口、窗口配置、嵌入前端资源
├── app.go                     # 绑定方法：项目选择 / 构建 / 运行 / 配置 / 控制台写入
├── models.go                  # 前后端交互的数据结构
├── version.go                 # pubspec.yaml 版本号读取、进位、写入、项目名
├── android_config.go          # AndroidManifest.xml、gradle-wrapper.properties 读写
├── windows_config.go          # Windows 标题、CMake UTF-8、启动图标配置
├── font_config.go             # 字体文件复制、pubspec / main.dart 字体配置
├── command.go                 # 命令执行、输出流转发、进程终止、设备列表解析
├── console_writer_windows.go  # Win32 控制台附加、WriteConsoleW / WriteConsoleInputW
├── core_test.go               # 单元测试
├── frontend/dist/             # index.html / style.css / main.js / 字体
├── build/                     # 应用图标与 Windows 资源（build/bin 已忽略）
└── wails.json                 # Wails 项目配置
```

---

## 依赖

- `github.com/wailsapp/wails/v2 v2.17.5`
- `golang.org/x/sys v0.49.0`（Win32 API）
- `gopkg.in/yaml.v3 v3.0.1`（解析 `pubspec.yaml`）

---

## 说明

- 所有文件操作与命令执行均在本地完成，不联网。
- 界面使用内置的 AlibabaPuHuiTi 字体，控制台使用 Consolas。
