package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx context.Context
	mu  sync.Mutex

	pubspecPath    string
	workingDir     string
	projectName    string
	currentVersion *VersionInfo
	running        bool

	commands *CommandService
}

func NewApp() *App {
	app := &App{}
	app.commands = NewCommandService(func(line string) {
		app.log(line)
	})
	return app
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// ------------------------------------------------------------------ 基础工具

func (a *App) log(line string) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "log:line", line)
	}
}

func (a *App) emitState() {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "state:update", a.GetState())
	}
}

func (a *App) GetState() ProjectState {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.stateLocked()
}

func (a *App) stateLocked() ProjectState {
	state := ProjectState{
		PubspecPath:      a.pubspecPath,
		WorkingDirectory: a.workingDir,
		ProjectName:      a.projectName,
		Running:          a.running,
	}
	if a.currentVersion != nil {
		state.Version = a.currentVersion.VersionString()
	}
	if a.workingDir != "" {
		state.HasAndroid = dirExists(filepath.Join(a.workingDir, "android"))
		state.HasWindows = dirExists(filepath.Join(a.workingDir, "windows"))
	}
	return state
}

func dirExists(path string) bool {
	if path == "" {
		return false
	}
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

func fileExists(path string) bool {
	if path == "" {
		return false
	}
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func (a *App) beginProjectTask() (string, string, bool) {
	a.mu.Lock()
	if a.running {
		a.mu.Unlock()
		a.log("[警告] 有任务正在执行中，请等待完成")
		return "", "", false
	}
	if a.workingDir == "" {
		a.mu.Unlock()
		a.log("[错误] 请先选择 pubspec.yaml 文件")
		return "", "", false
	}
	wd, ps := a.workingDir, a.pubspecPath
	a.running = true
	a.mu.Unlock()
	a.emitState()
	return wd, ps, true
}

func (a *App) endTask() {
	a.mu.Lock()
	a.running = false
	a.mu.Unlock()
	a.emitState()
}

func (a *App) setRunning(value bool) {
	a.mu.Lock()
	a.running = value
	a.mu.Unlock()
	a.emitState()
}

func (a *App) openFolder(path string) {
	a.log("> explorer " + path)
	cmd := exec.Command("explorer", path)
	if err := cmd.Start(); err == nil {
		go func() { _ = cmd.Wait() }()
	}
}

// ------------------------------------------------------------------ 项目选择 / 配置读取

func (a *App) PickPubspec() ProjectState {
	if a.ctx == nil {
		return a.GetState()
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择 pubspec.yaml 文件",
		Filters: []runtime.FileFilter{
			{DisplayName: "YAML 文件 (*.yaml)", Pattern: "*.yaml"},
		},
	})
	if err != nil || path == "" {
		return a.GetState()
	}
	if !strings.HasSuffix(path, "pubspec.yaml") {
		a.log("[错误] 请选择 pubspec.yaml 文件")
		return a.GetState()
	}

	workingDir := filepath.Dir(path)
	projectName := GetProjectName(path)
	currentVersion := ReadVersion(path)

	a.mu.Lock()
	a.pubspecPath = path
	a.workingDir = workingDir
	a.projectName = projectName
	a.currentVersion = currentVersion
	a.mu.Unlock()

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "console:clear")
	}
	a.emitState()

	a.log("项目: " + projectName)
	a.log("路径: " + workingDir)
	versionText := "未知"
	if currentVersion != nil {
		versionText = currentVersion.VersionString()
	}
	a.log("版本: " + versionText)
	return a.GetState()
}

func (a *App) PickFontFile() string {
	if a.ctx == nil {
		return ""
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择字体文件",
		Filters: []runtime.FileFilter{
			{DisplayName: "字体文件 (*.ttf;*.otf;*.woff;*.woff2)", Pattern: "*.ttf;*.otf;*.woff;*.woff2"},
		},
	})
	if err != nil {
		return ""
	}
	return path
}

func (a *App) PickIconFile() string {
	if a.ctx == nil {
		return ""
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择应用图标",
		Filters: []runtime.FileFilter{
			{DisplayName: "图片文件 (*.png;*.jpg;*.jpeg;*.bmp;*.gif;*.ico;*.webp)", Pattern: "*.png;*.jpg;*.jpeg;*.bmp;*.gif;*.ico;*.webp"},
		},
	})
	if err != nil {
		return ""
	}
	return path
}

func (a *App) PickProjectDirectory() string {
	if a.ctx == nil {
		return ""
	}
	path, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择项目创建目录",
	})
	if err != nil {
		return ""
	}
	return path
}

func (a *App) GetWindowTitle() ConfigValue {
	a.mu.Lock()
	wd := a.workingDir
	a.mu.Unlock()
	if wd == "" {
		return ConfigValue{}
	}
	title, ok := ReadWindowTitle(wd)
	return ConfigValue{OK: ok, Value: title}
}

func (a *App) GetApkLabel() ConfigValue {
	a.mu.Lock()
	wd := a.workingDir
	a.mu.Unlock()
	if wd == "" {
		return ConfigValue{}
	}
	label, ok := ReadApkLabel(wd)
	return ConfigValue{OK: ok, Value: label}
}

func (a *App) GetGradleUrl() ConfigValue {
	a.mu.Lock()
	wd := a.workingDir
	a.mu.Unlock()
	if wd == "" {
		return ConfigValue{}
	}
	url, ok := ReadGradleDistributionUrl(wd)
	return ConfigValue{OK: ok, Value: url}
}

func (a *App) GetIconConfig() IconConfigInfo {
	a.mu.Lock()
	ps := a.pubspecPath
	a.mu.Unlock()
	info := IconConfigInfo{}
	if ps == "" {
		return info
	}
	cfg := ReadCurrentIconConfig(ps)
	if cfg == nil {
		return info
	}
	info.HasExisting = true
	info.HasAndroid = cfg.HasAndroid
	info.HasWindows = cfg.HasWindows
	info.ImagePath = cfg.ImagePath
	return info
}

func (a *App) GetFontConfig() FontConfigInfo {
	a.mu.Lock()
	wd := a.workingDir
	a.mu.Unlock()
	info := FontConfigInfo{}
	if wd == "" {
		return info
	}
	cfg := ReadCurrentFontConfig(wd)
	if cfg == nil {
		return info
	}
	info.HasExisting = true
	info.FontFamilyName = cfg.FontFamilyName
	info.Scope = string(cfg.Scope)
	return info
}

// ------------------------------------------------------------------ 构建 / 运行 / 创建

func (a *App) BuildAndroid() {
	wd, ps, ok := a.beginProjectTask()
	if !ok {
		return
	}
	defer a.endTask()

	a.log("========== 构建 Android APK ==========")

	apkLabel, found := ReadApkLabel(wd)
	if !found {
		a.log("[错误] 无法读取 AndroidManifest.xml 中的 android:label")
		return
	}
	a.log("APK 名称: " + apkLabel)

	current := ReadVersion(ps)
	if current == nil {
		a.log("[错误] 无法读取版本号")
		return
	}
	a.log("当前版本: " + current.VersionString())

	newVersion := BumpVersion(*current)
	a.log("新版本号: " + newVersion.VersionString())

	if !WriteVersion(ps, newVersion) {
		a.log("[错误] 版本号写入失败")
		return
	}
	a.log("版本号已更新")

	result := a.commands.Run("flutter", []string{"build", "apk", "--split-per-abi", "--target-platform", "android-arm64"}, wd)
	if result.ExitCode == 0 {
		a.log("构建成功!")

		apkDir := filepath.Join(wd, "build", "app", "outputs", "flutter-apk")
		originalApk := filepath.Join(apkDir, "app-arm64-v8a-release.apk")
		newApkName := fmt.Sprintf("v%d.%d.%d-%s.apk", newVersion.Major, newVersion.Minor, newVersion.Patch, apkLabel)
		newApkPath := filepath.Join(apkDir, newApkName)

		if fileExists(originalApk) {
			if fileExists(newApkPath) {
				_ = os.Remove(newApkPath)
			}
			if err := os.Rename(originalApk, newApkPath); err != nil {
				a.log("[EXCEPTION] " + err.Error())
				return
			}
			a.log("APK 已重命名为: " + newApkName)
			a.openFolder(apkDir)
		} else {
			a.log("[警告] 未找到构建产物: " + originalApk)
		}

		a.mu.Lock()
		v := newVersion
		a.currentVersion = &v
		a.mu.Unlock()
		a.emitState()
	} else {
		a.log(fmt.Sprintf("[错误] 构建失败 (exitCode: %d)", result.ExitCode))
	}
}

func (a *App) BuildWindows() {
	wd, ps, ok := a.beginProjectTask()
	if !ok {
		return
	}
	defer a.endTask()

	a.log("========== 构建 Windows ==========")

	current := ReadVersion(ps)
	if current == nil {
		a.log("[错误] 无法读取版本号")
		return
	}
	a.log("版本: " + current.VersionString())

	result := a.commands.Run("flutter", []string{"build", "windows", "--release"}, wd)
	if result.ExitCode == 0 {
		a.log("构建成功!")

		releaseDir := filepath.Join(wd, "build", "windows", "x64", "runner", "Release")
		windowTitle, found := ReadWindowTitle(wd)
		if !found {
			a.mu.Lock()
			windowTitle = a.projectName
			a.mu.Unlock()
		}
		newFolderName := fmt.Sprintf("v%d.%d.%d_%s", current.Major, current.Minor, current.Patch, windowTitle)
		newFolderPath := filepath.Join(wd, "build", "windows", "x64", "runner", newFolderName)

		if dirExists(releaseDir) {
			if dirExists(newFolderPath) {
				if err := os.RemoveAll(newFolderPath); err != nil {
					a.log("[EXCEPTION] " + err.Error())
					return
				}
			}
			if err := os.Rename(releaseDir, newFolderPath); err != nil {
				a.log("[EXCEPTION] " + err.Error())
				return
			}
			a.log("Release 已重命名为: " + newFolderName)
			a.openFolder(filepath.Join(wd, "build", "windows", "x64", "runner"))
		} else {
			a.log("[警告] 未找到构建产物: " + releaseDir)
		}
	} else {
		a.log(fmt.Sprintf("[错误] 构建失败 (exitCode: %d)", result.ExitCode))
	}
}

func (a *App) CreateProject(directory string, projectName string, platforms []string) {
	a.mu.Lock()
	if a.running {
		a.mu.Unlock()
		a.log("[警告] 有任务正在执行中，请等待完成")
		return
	}
	a.running = true
	a.mu.Unlock()
	a.emitState()
	defer a.endTask()

	a.log("========== 创建 Flutter 项目 ==========")
	a.log("目录: " + directory)
	a.log("项目名: " + projectName)
	platformText := "默认全部"
	if len(platforms) > 0 {
		platformText = strings.Join(platforms, ", ")
	}
	a.log("平台: " + platformText)

	args := []string{"create"}
	if len(platforms) > 0 {
		args = append(args, "--platforms", strings.Join(platforms, ","))
	}
	args = append(args, projectName)

	result := a.commands.Run("flutter", args, directory)
	if result.ExitCode == 0 {
		a.log("项目创建成功!")
		a.log("路径: " + directory + "\\" + projectName)
	} else {
		a.log(fmt.Sprintf("[错误] 项目创建失败 (exitCode: %d)", result.ExitCode))
	}
}

func (a *App) runAndroidOnDevice(wd string, deviceID string) {
	a.log("正在启动项目到 " + deviceID + " ...")
	result := a.commands.Run("flutter", []string{"run", "-d", deviceID}, wd)
	a.log(fmt.Sprintf("运行结束 (exitCode: %d)", result.ExitCode))
}

func (a *App) RunAndroid(deviceID string) RunResult {
	wd, _, ok := a.beginProjectTask()
	if !ok {
		return RunResult{}
	}

	if deviceID != "" {
		defer a.endTask()
		a.runAndroidOnDevice(wd, deviceID)
		return RunResult{}
	}

	a.log("========== 运行 Android ==========")
	a.log("正在搜索安卓设备...")

	devices := a.commands.GetFlutterDevices(wd)
	if len(devices) == 0 {
		a.log("[错误] 未找到可用的安卓设备")
		a.log("请检查:")
		a.log("  1. 模拟器是否已启动?")
		a.log("  2. 真机是否已连接并开启 USB 调试?")
		a.endTask()
		return RunResult{}
	}

	if len(devices) == 1 {
		defer a.endTask()
		device := devices[0]
		a.log(fmt.Sprintf("找到设备: %s (%s)", device.Name, device.ID))
		a.runAndroidOnDevice(wd, device.ID)
		return RunResult{}
	}

	a.log(fmt.Sprintf("找到 %d 个安卓设备:", len(devices)))
	for i, device := range devices {
		a.log(fmt.Sprintf("  [%d] %s (%s)", i, device.Name, device.ID))
	}
	return RunResult{NeedSelect: true, Devices: devices}
}

func (a *App) RunAndroidDevice(deviceID string) {
	a.mu.Lock()
	wd := a.workingDir
	needStart := !a.running
	if needStart {
		a.running = true
	}
	a.mu.Unlock()
	if wd == "" {
		a.log("[错误] 请先选择 pubspec.yaml 文件")
		if needStart {
			a.setRunning(false)
		}
		return
	}
	if needStart {
		a.emitState()
	}
	defer a.endTask()
	a.runAndroidOnDevice(wd, deviceID)
}

func (a *App) CancelRunAndroid() {
	a.log("已取消选择设备")
	a.setRunning(false)
}

func (a *App) RunWindows() {
	wd, _, ok := a.beginProjectTask()
	if !ok {
		return
	}
	defer a.endTask()

	a.log("========== 运行 Windows ==========")
	result := a.commands.Run("flutter", []string{"run", "-d", "windows", "--profile"}, wd)
	a.log(fmt.Sprintf("运行结束 (exitCode: %d)", result.ExitCode))
}

func (a *App) CreatePlatform(platform string, confirmed bool) {
	wd, _, ok := a.beginProjectTask()
	if !ok {
		return
	}
	defer a.endTask()

	displayName := "Android"
	dirName := "android"
	args := []string{"create", ".", "--platforms", "android"}
	if platform == "windows" {
		displayName = "Windows"
		dirName = "windows"
		args = []string{"create", ".", "--platforms", "windows"}
	}

	a.log("========== 创建 " + displayName + " 平台 ==========")

	if dirExists(filepath.Join(wd, dirName)) {
		a.log("检测到已存在 " + dirName + " 目录")
		if !confirmed {
			a.log("已取消创建")
			return
		}
	}

	result := a.commands.Run("flutter", args, wd)
	a.log(fmt.Sprintf("执行结束 (exitCode: %d)", result.ExitCode))
}

func (a *App) KillAdb() {
	a.log("========== 终止 ADB 进程 ==========")
	result := a.commands.Run("taskkill", []string{"/f", "/im", "adb.exe"}, "")
	a.log(fmt.Sprintf("执行结束 (exitCode: %d)", result.ExitCode))
}

func (a *App) FlutterClean() {
	wd, _, ok := a.beginProjectTask()
	if !ok {
		return
	}
	defer a.endTask()

	a.log("========== Flutter Clean ==========")
	result := a.commands.Run("flutter", []string{"clean"}, wd)
	a.log(fmt.Sprintf("执行结束 (exitCode: %d)", result.ExitCode))
}

func (a *App) FlutterPubUpgrade() {
	wd, _, ok := a.beginProjectTask()
	if !ok {
		return
	}
	defer a.endTask()

	a.log("========== 升级 Flutter 包 ==========")
	result := a.commands.Run("flutter", []string{"pub", "upgrade"}, wd)
	a.log(fmt.Sprintf("执行结束 (exitCode: %d)", result.ExitCode))
}

func (a *App) BumpBuildNumber() {
	a.mu.Lock()
	ps := a.pubspecPath
	a.mu.Unlock()

	if ps == "" {
		a.log("[错误] 请先选择 pubspec.yaml 文件")
		return
	}

	current := ReadVersion(ps)
	if current == nil {
		a.log("[错误] 无法读取版本号")
		return
	}

	newVersion := BumpBuild(*current)
	a.log(fmt.Sprintf("构建号: %d → %d", current.Build, newVersion.Build))

	if WriteVersion(ps, newVersion) {
		a.log("版本号已更新: " + newVersion.VersionString())
		a.mu.Lock()
		v := newVersion
		a.currentVersion = &v
		a.mu.Unlock()
		a.emitState()
	} else {
		a.log("[错误] 版本号写入失败")
	}
}

// ------------------------------------------------------------------ 配置修改

func (a *App) ApplyWindowTitle(newTitle string) {
	a.mu.Lock()
	wd := a.workingDir
	a.mu.Unlock()
	if wd == "" {
		a.log("[错误] 请先选择 pubspec.yaml 文件")
		return
	}

	currentTitle, found := ReadWindowTitle(wd)
	if !found {
		a.log("[错误] 未找到 windows/runner/main.cpp 或无法解析当前标题")
		return
	}

	a.log("========== 修改 Windows 窗口标题 ==========")
	a.log("当前标题: " + currentTitle)
	a.log("新标题: " + newTitle)

	if SetWindowTitle(wd, newTitle) {
		a.log("窗口标题修改成功")
	} else {
		a.log("[错误] 窗口标题修改失败")
	}

	if EnsureCMakeUtf8Support(wd) {
		a.log("CMakeLists.txt UTF-8 支持已确保")
	} else {
		a.log("[警告] CMakeLists.txt UTF-8 支持配置失败")
	}
}

func (a *App) ApplyApkLabel(newLabel string) {
	a.mu.Lock()
	wd := a.workingDir
	a.mu.Unlock()
	if wd == "" {
		a.log("[错误] 请先选择 pubspec.yaml 文件")
		return
	}

	currentLabel, found := ReadApkLabel(wd)
	if !found {
		a.log("[错误] 无法读取 AndroidManifest.xml 中的 android:label")
		return
	}

	a.log("========== 修改 APK 名称 ==========")
	a.log("当前名称: " + currentLabel)
	a.log("新名称: " + newLabel)

	if SetApkLabel(wd, newLabel) {
		a.log("APK 名称修改成功")
	} else {
		a.log("[错误] APK 名称修改失败")
	}
}

func (a *App) ApplyGradleUrl(newUrl string) {
	a.mu.Lock()
	wd := a.workingDir
	a.mu.Unlock()
	if wd == "" {
		a.log("[错误] 请先选择 pubspec.yaml 文件")
		return
	}

	currentUrl, found := ReadGradleDistributionUrl(wd)
	if !found {
		a.log("[错误] 无法读取 gradle-wrapper.properties")
		return
	}

	a.log("========== 修改 Gradle 源 ==========")
	a.log("当前源: " + currentUrl)
	a.log("新源: " + newUrl)

	if SetGradleDistributionUrl(wd, newUrl) {
		a.log("Gradle 源修改成功")
	} else {
		a.log("[错误] Gradle 源修改失败")
	}
}

func (a *App) ApplyIconConfig(iconPath string, hasAndroid bool, hasWindows bool) {
	a.mu.Lock()
	ps := a.pubspecPath
	wd := a.workingDir
	a.mu.Unlock()
	if wd == "" || ps == "" {
		a.log("[错误] 请先选择 pubspec.yaml 文件")
		return
	}

	a.log("========== 设置应用图标 ==========")
	iconPathLabel := "使用已有图标"
	if iconPath != "" {
		iconPathLabel = iconPath
	}
	a.log("图标路径: " + iconPathLabel)
	platformLabel := ""
	if hasAndroid {
		platformLabel += "Android "
	}
	if hasWindows {
		platformLabel += "Windows"
	}
	a.log("平台: " + platformLabel)

	if !ConfigureLauncherIcons(ps, iconPath, hasAndroid, hasWindows) {
		a.log("[错误] 图标配置写入失败")
		return
	}
	a.log("pubspec.yaml 图标配置已写入")

	a.mu.Lock()
	if a.running {
		a.mu.Unlock()
		a.log("[警告] 有任务正在执行中，请等待完成")
		return
	}
	a.running = true
	a.mu.Unlock()
	a.emitState()
	defer a.endTask()

	if EnsureLauncherIconsDependency(ps) {
		a.log("已添加 flutter_launcher_icons 到 dev_dependencies")
		a.log("正在执行 flutter pub get ...")
		getResult := a.commands.Run("flutter", []string{"pub", "get"}, wd)
		if getResult.ExitCode != 0 {
			a.log("[错误] flutter pub get 失败")
			return
		}
		a.log("依赖安装完成")
	}

	a.log("正在运行 flutter_launcher_icons ...")
	runResult := a.commands.Run("dart", []string{"run", "flutter_launcher_icons"}, wd)
	if runResult.ExitCode == 0 {
		a.log("图标设置成功!")
	} else {
		a.log(fmt.Sprintf("[错误] 图标生成失败 (exitCode: %d)", runResult.ExitCode))
	}
}

func (a *App) ApplyFontConfig(fontPath string, fontFamilyName string, scopeValue string) {
	a.mu.Lock()
	ps := a.pubspecPath
	wd := a.workingDir
	a.mu.Unlock()
	if wd == "" || ps == "" {
		a.log("[错误] 请先选择 pubspec.yaml 文件")
		return
	}

	scope := ParseFontScope(scopeValue)
	a.log("========== 设置字体 ==========")
	a.log("字体名称: " + fontFamilyName)
	a.log("范围: " + scope.Label())

	if fontPath != "" {
		fontFileName := filepath.Base(fontPath)
		if !CopyFontToAssets(wd, fontPath) {
			a.log("[错误] 字体文件复制失败")
			return
		}
		a.log("字体文件已复制到 assets/" + fontFileName)

		if !ConfigureFontInPubspec(ps, fontFileName, fontFamilyName) {
			a.log("[错误] pubspec.yaml 字体配置写入失败")
			return
		}
		a.log("pubspec.yaml 字体配置已写入")
	}

	if !SetFontFamilyInMainDart(wd, fontFamilyName, scope) {
		a.log("[错误] main.dart 字体设置写入失败")
		return
	}
	a.log("main.dart 字体设置已写入")
}

// ------------------------------------------------------------------ 进程控制 / 控制台写入

func (a *App) KillCurrentProcess() {
	a.commands.KillCurrentProcess()
	a.setRunning(false)
}

func (a *App) FindProcesses() []ConsoleProcess {
	return FindProcesses()
}

func (a *App) SendToConsole(pid int, mode string, addEnter bool, text string) SendResult {
	sendText := text
	if addEnter {
		sendText += "\r"
	}

	var ok bool
	var errCode int
	if mode == "display" {
		ok, errCode = WriteToConsole(pid, sendText)
	} else {
		ok, errCode = SendInputToConsole(pid, sendText)
	}
	return SendResult{OK: ok, Err: errCode}
}
