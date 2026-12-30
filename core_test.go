package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"
)

func writeTestFile(t *testing.T, dir, rel, content string) string {
	t.Helper()
	path := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func TestVersionService(t *testing.T) {
	dir := t.TempDir()
	pubspec := writeTestFile(t, dir, "pubspec.yaml", "name: demo_app\ndescription: test\nversion: 1.2.9+7\n")
	if name := GetProjectName(pubspec); name != "demo_app" {
		t.Fatalf("project name = %q, want demo_app", name)
	}
	v := ReadVersion(pubspec)
	if v == nil || *v != (VersionInfo{Major: 1, Minor: 2, Patch: 9, Build: 7}) {
		t.Fatalf("version = %+v", v)
	}
	if v.VersionString() != "1.2.9+7" || v.DisplayVersion() != "1.2.9" {
		t.Fatalf("formatting wrong: %s / %s", v.VersionString(), v.DisplayVersion())
	}

	bumped := BumpVersion(*v)
	if bumped.VersionString() != "1.3.0+7" {
		t.Fatalf("bumpVersion = %s, want 1.3.0+7", bumped.VersionString())
	}
	carry := BumpVersion(VersionInfo{Major: 1, Minor: 9, Patch: 9, Build: 2})
	if carry.VersionString() != "2.0.0+2" {
		t.Fatalf("bump carry = %s, want 2.0.0+2", carry.VersionString())
	}
	build := BumpBuild(*v)
	if build.VersionString() != "1.2.9+8" {
		t.Fatalf("bumpBuild = %s, want 1.2.9+8", build.VersionString())
	}
	if !WriteVersion(pubspec, bumped) {
		t.Fatal("WriteVersion returned false")
	}
	content := readTestFile(t, pubspec)
	if !strings.Contains(content, "version: 1.3.0+7") || !strings.Contains(content, "name: demo_app") {
		t.Fatalf("unexpected pubspec content: %q", content)
	}
	if got := ReadVersion(pubspec); got == nil || got.VersionString() != "1.3.0+7" {
		t.Fatalf("read back version = %+v", got)
	}

	invalid := writeTestFile(t, dir, "invalid/pubspec.yaml", "name: x\nversion: 1.2.3\n")
	if ReadVersion(invalid) != nil {
		t.Fatal("expected nil for version without build number")
	}
	if WriteVersion(invalid, bumped) {
		t.Fatal("WriteVersion should fail when version pattern missing")
	}
}

func TestAndroidConfig(t *testing.T) {
	dir := t.TempDir()
	manifest := writeTestFile(t, dir, `android/app/src/main/AndroidManifest.xml`,
		"<manifest>\n  <application android:name=\"x\" android:label=\"旧题库\" android:icon=\"y\">\n  </application>\n</manifest>\n")
	label, ok := ReadApkLabel(dir)
	if !ok || label != "旧题库" {
		t.Fatalf("ReadApkLabel = %q, %v", label, ok)
	}
	if !SetApkLabel(dir, "新题库") {
		t.Fatal("SetApkLabel returned false")
	}
	if got, _ := ReadApkLabel(dir); got != "新题库" {
		t.Fatalf("label after set = %q", got)
	}
	if !strings.Contains(readTestFile(t, manifest), `android:name="x" android:label="新题库"`) {
		t.Fatalf("manifest corrupted: %q", readTestFile(t, manifest))
	}

	gradle := writeTestFile(t, dir, `android/gradle/wrapper/gradle-wrapper.properties`,
		"distributionBase=GRADLE_USER_HOME\r\ndistributionUrl=https\\://services.gradle.org/distributions/gradle-8.9-all.zip\r\nzipStoreBase=GRADLE_USER_HOME\r\n")
	url, ok := ReadGradleDistributionUrl(dir)
	if !ok || url != `https\://services.gradle.org/distributions/gradle-8.9-all.zip` {
		t.Fatalf("ReadGradleDistributionUrl = %q, %v", url, ok)
	}
	newUrl := `https\://mirrors.cloud.tencent.com/gradle/gradle-8.9-all.zip`
	if !SetGradleDistributionUrl(dir, newUrl) {
		t.Fatal("SetGradleDistributionUrl returned false")
	}
	content := readTestFile(t, gradle)
	if !strings.Contains(content, "distributionUrl="+newUrl+"\r\n") {
		t.Fatalf("gradle properties unexpected: %q", content)
	}
	if !strings.Contains(content, "distributionBase=GRADLE_USER_HOME\r\n") {
		t.Fatalf("gradle properties CRLF not preserved: %q", content)
	}
	if got, _ := ReadGradleDistributionUrl(dir); got != newUrl {
		t.Fatalf("url after set = %q", got)
	}
}

func TestWindowsConfig(t *testing.T) {
	dir := t.TempDir()
	mainCpp := writeTestFile(t, dir, "windows/runner/main.cpp",
		"int main() {\n  window.Create(L\"tool_s\", WS_OVERLAPPEDWINDOW, ...);\n}\n")
	title, ok := ReadWindowTitle(dir)
	if !ok || title != "tool_s" {
		t.Fatalf("ReadWindowTitle = %q, %v", title, ok)
	}
	if !SetWindowTitle(dir, "新工具箱") {
		t.Fatal("SetWindowTitle returned false")
	}
	if got, _ := ReadWindowTitle(dir); got != "新工具箱" {
		t.Fatalf("title after set = %q", got)
	}
	if !strings.Contains(readTestFile(t, mainCpp), `window.Create(L"新工具箱"`) {
		t.Fatalf("main.cpp not updated: %q", readTestFile(t, mainCpp))
	}

	cmake := writeTestFile(t, dir, "windows/runner/CMakeLists.txt",
		"add_executable(${BINARY_NAME} WIN32 main.cpp)\n\ntarget_compile_definitions(${BINARY_NAME} PRIVATE \"NOMINMAX\")\n")
	if !EnsureCMakeUtf8Support(dir) {
		t.Fatal("EnsureCMakeUtf8Support returned false")
	}
	cmakeContent := readTestFile(t, cmake)
	if !strings.Contains(cmakeContent, "target_compile_definitions(${BINARY_NAME} PRIVATE \"NOMINMAX\")\n\ntarget_compile_options(${BINARY_NAME} PRIVATE /utf-8)") {
		t.Fatalf("cmake not updated: %q", cmakeContent)
	}
	if !EnsureCMakeUtf8Support(dir) {
		t.Fatal("second EnsureCMakeUtf8Support returned false")
	}
	if strings.Count(readTestFile(t, cmake), "/utf-8") != 1 {
		t.Fatalf("cmake duplicated utf-8 flag: %q", readTestFile(t, cmake))
	}
}

func TestIconConfig(t *testing.T) {
	dir := t.TempDir()
	pubspec := writeTestFile(t, dir, "pubspec.yaml", "name: demo\nversion: 1.0.0+1\n\ndependencies:\n  flutter:\n    sdk: flutter\n\ndev_dependencies:\n  flutter_lints: ^6.0.0\n\nflutter:\n  uses-material-design: true\n\nflutter_launcher_icons:\n  android: true\n  image_path: \"old.png\"\n")
	cfg := ReadCurrentIconConfig(pubspec)
	if cfg == nil || !cfg.HasAndroid || cfg.HasWindows || cfg.ImagePath != "old.png" {
		t.Fatalf("ReadCurrentIconConfig = %+v", cfg)
	}

	if !EnsureLauncherIconsDependency(pubspec) {
		t.Fatal("first EnsureLauncherIconsDependency should add dependency")
	}
	if EnsureLauncherIconsDependency(pubspec) {
		t.Fatal("second EnsureLauncherIconsDependency should return false")
	}
	if !strings.Contains(readTestFile(t, pubspec), "dev_dependencies:\n  flutter_launcher_icons: \"^0.14.3\"\n  flutter_lints: ^6.0.0") {
		t.Fatalf("dev_dependencies not updated: %q", readTestFile(t, pubspec))
	}

	iconSource := writeTestFile(t, dir, "src/new_icon.png", "PNG-DATA")
	if !ConfigureLauncherIcons(pubspec, iconSource, true, true) {
		t.Fatal("ConfigureLauncherIcons returned false")
	}
	if got := readTestFile(t, filepath.Join(dir, "assets", "icon.png")); got != "PNG-DATA" {
		t.Fatalf("icon copy = %q", got)
	}
	content := readTestFile(t, pubspec)
	want := "flutter_launcher_icons:\n  android: true\n  windows:\n    generate: true\n  image_path: \"assets/icon.png\"\n"
	if !strings.HasSuffix(content, "\n"+want) {
		t.Fatalf("icon config wrong:\n%s", content)
	}
	if strings.Count(content, "flutter_launcher_icons:\n") != 1 {
		t.Fatalf("duplicate launcher icons section:\n%s", content)
	}
	if !strings.Contains(content, "  flutter_launcher_icons: \"^0.14.3\"") {
		t.Fatalf("dev dependency lost:\n%s", content)
	}
	cfg = ReadCurrentIconConfig(pubspec)
	if cfg == nil || !cfg.HasAndroid || !cfg.HasWindows || cfg.ImagePath != "assets/icon.png" {
		t.Fatalf("ReadCurrentIconConfig after configure = %+v", cfg)
	}
}

func TestFontConfig(t *testing.T) {
	dir := t.TempDir()
	mainDart := writeTestFile(t, dir, "lib/main.dart", `import 'package:flutter/material.dart';

void main() {
  runApp(const ToolSApp());
}

class ToolSApp extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'Flutter 工具箱',
      debugShowCheckedModeBanner: false,
      theme: ThemeData(
        fontFamily: Platform.isWindows ? 'AlibabaPuHuiTi' : null,
        colorScheme: ColorScheme.fromSeed(seedColor: Colors.indigo),
        useMaterial3: true,
      ),
      home: const HomeScreen(),
    );
  }
}
`)
	cfg := ReadCurrentFontConfig(dir)
	if cfg == nil || cfg.FontFamilyName != "AlibabaPuHuiTi" || cfg.Scope != FontScopeWindows {
		t.Fatalf("ReadCurrentFontConfig = %+v", cfg)
	}

	if !SetFontFamilyInMainDart(dir, "FangSong", FontScopeAndroid) {
		t.Fatal("SetFontFamilyInMainDart android returned false")
	}
	content := readTestFile(t, mainDart)
	if !strings.HasPrefix(content, "import 'dart:io';\n") {
		t.Fatalf("dart:io import missing: %q", content)
	}
	if !strings.Contains(content, "fontFamily: Platform.isAndroid ? 'FangSong' : null,") {
		t.Fatalf("android font line missing: %q", content)
	}
	if strings.Contains(content, "Platform.isWindows ? 'AlibabaPuHuiTi'") {
		t.Fatalf("old font line not removed: %q", content)
	}
	if cfg := ReadCurrentFontConfig(dir); cfg == nil || cfg.FontFamilyName != "FangSong" || cfg.Scope != FontScopeAndroid {
		t.Fatalf("ReadCurrentFontConfig after android = %+v", cfg)
	}

	if !SetFontFamilyInMainDart(dir, "MyFont", FontScopeAll) {
		t.Fatal("SetFontFamilyInMainDart all returned false")
	}
	content = readTestFile(t, mainDart)
	if strings.Count(content, "import 'dart:io';") != 1 {
		t.Fatalf("unexpected dart:io imports: %q", content)
	}
	if !strings.Contains(content, "        fontFamily: 'MyFont',\n") {
		t.Fatalf("all font line missing: %q", content)
	}
	if cfg := ReadCurrentFontConfig(dir); cfg == nil || cfg.FontFamilyName != "MyFont" || cfg.Scope != FontScopeAll {
		t.Fatalf("ReadCurrentFontConfig after all = %+v", cfg)
	}

	pubspec := writeTestFile(t, dir, "pubspec.yaml", "name: demo\nversion: 1.0.0+1\n\nflutter:\n  uses-material-design: true\n  fonts:\n    - family: OldFont\n      fonts:\n        - asset: assets/old.ttf\n")
	fontSource := writeTestFile(t, dir, "src/MyFont.ttf", "FONT-BYTES")
	if !CopyFontToAssets(dir, fontSource) {
		t.Fatal("CopyFontToAssets returned false")
	}
	if got := readTestFile(t, filepath.Join(dir, "assets", "MyFont.ttf")); got != "FONT-BYTES" {
		t.Fatalf("font copy = %q", got)
	}
	if !ConfigureFontInPubspec(pubspec, "MyFont.ttf", "MyFont") {
		t.Fatal("ConfigureFontInPubspec returned false")
	}
	pubspecContent := readTestFile(t, pubspec)
	if strings.Contains(pubspecContent, "OldFont") || strings.Contains(pubspecContent, "old.ttf") {
		t.Fatalf("old font block not removed:\n%s", pubspecContent)
	}
	wantFontBlock := "  fonts:\n    - family: MyFont\n      fonts:\n        - asset: assets/MyFont.ttf\n"
	if !strings.Contains(pubspecContent, wantFontBlock) {
		t.Fatalf("new font block missing:\n%s", pubspecContent)
	}
	if strings.Count(pubspecContent, "uses-material-design: true") != 1 {
		t.Fatalf("uses-material-design corrupted:\n%s", pubspecContent)
	}
}

func TestCommandHelpers(t *testing.T) {
	if !isMirrorWarning("Flutter assets will be downloaded from https://mirror") {
		t.Fatal("expected first mirror warning to match")
	}
	if !isMirrorWarning("Make sure you trust this source") {
		t.Fatal("expected second mirror warning to match")
	}
	if isMirrorWarning("normal line") {
		t.Fatal("unexpected mirror warning match")
	}

	output := "Launching lib/main.dart...\n[\n  {\"id\": \"emulator-5554\", \"name\": \"sdk gphone64 x86 64\", \"targetPlatform\": \"android-x64\"},\n  {\"id\": \"windows\", \"name\": \"Windows\", \"targetPlatform\": \"windows-x64\"},\n  {\"id\": \"android-2\", \"targetPlatform\": \"android-arm64\"}\n]\ntrailing line\n"
	devices, err := ParseFlutterDevices(output)
	if err != nil {
		t.Fatalf("ParseFlutterDevices error: %v", err)
	}
	if len(devices) != 2 {
		t.Fatalf("devices count = %d, want 2: %+v", len(devices), devices)
	}
	if devices[0].ID != "emulator-5554" || devices[0].Name != "sdk gphone64 x86 64" || devices[0].TargetPlatform != "android-x64" {
		t.Fatalf("device[0] = %+v", devices[0])
	}
	if devices[1].ID != "android-2" || devices[1].Name != "Unknown" || devices[1].TargetPlatform != "android-arm64" {
		t.Fatalf("device[1] = %+v", devices[1])
	}
	if _, err := ParseFlutterDevices("no array here"); err != nil {
		t.Fatalf("missing array should not error, got %v", err)
	}
	if _, err := ParseFlutterDevices("[{broken json]"); err == nil {
		t.Fatal("expected JSON parse error")
	}
}

func TestCommandServiceRun(t *testing.T) {
	lines := make([]string, 0)
	svc := NewCommandService(func(line string) { lines = append(lines, line) })

	res := svc.Run("cmd", []string{"/C", "echo", "hello", "tool"}, t.TempDir())
	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, output=%q", res.ExitCode, res.Output)
	}
	if !strings.Contains(res.Output, "hello tool") {
		t.Fatalf("output = %q", res.Output)
	}
	if len(lines) == 0 || lines[0] != "> cmd /C echo hello tool" {
		t.Fatalf("command log = %#v", lines)
	}

	lines = nil
	res = svc.Run("cmd", []string{"/C", "exit", "3"}, t.TempDir())
	if res.ExitCode != 3 {
		t.Fatalf("exit code = %d, want 3", res.ExitCode)
	}

	lines = nil
	res = svc.Run("cmd", []string{"/C", "echo", "Flutter", "assets", "will", "be", "downloaded", "from", "mirror"}, t.TempDir())
	if strings.Contains(res.Output, "Flutter assets will be downloaded from") {
		t.Fatalf("mirror warning not filtered: %q", res.Output)
	}
	for i, line := range lines {
		if i > 0 && strings.Contains(line, "Flutter assets will be downloaded from") {
			t.Fatalf("mirror warning logged as output: %#v", lines)
		}
	}
}

func TestConsoleWriterHelpers(t *testing.T) {
	if size := unsafe.Sizeof(keyEventRecord{}); size != 16 {
		t.Fatalf("KEY_EVENT_RECORD size = %d, want 16", size)
	}
	if size := unsafe.Sizeof(inputRecord{}); size != 20 {
		t.Fatalf("INPUT_RECORD size = %d, want 20", size)
	}
	parts := parseCSVLine(`"chrome.exe","1234","Console","1","12,345 K"`)
	if len(parts) != 5 || parts[0] != "chrome.exe" || parts[1] != "1234" || parts[4] != "12,345 K" {
		t.Fatalf("parseCSVLine = %#v", parts)
	}
	if procs := FindProcesses(); procs == nil {
		t.Fatal("FindProcesses should return non-nil slice")
	}
	if ok, errCode := WriteToConsole(2099999999, "hello"); ok || errCode == 0 {
		t.Fatalf("WriteToConsole invalid pid = %v, %d", ok, errCode)
	}
	if ok, errCode := SendInputToConsole(2099999999, "hello"); ok || errCode == 0 {
		t.Fatalf("SendInputToConsole invalid pid = %v, %d", ok, errCode)
	}
}

func TestAppConfigFlows(t *testing.T) {
	dir := t.TempDir()
	pubspec := writeTestFile(t, dir, "pubspec.yaml", "name: demo\nversion: 1.0.0+1\n\nflutter:\n  uses-material-design: true\n")
	writeTestFile(t, dir, "windows/runner/main.cpp", "window.Create(L\"old\", WS_OVERLAPPEDWINDOW);\n")
	writeTestFile(t, dir, "windows/runner/CMakeLists.txt", "target_compile_definitions(${BINARY_NAME} PRIVATE \"NOMINMAX\")\n")
	writeTestFile(t, dir, "android/app/src/main/AndroidManifest.xml", "<application android:label=\"旧名称\"></application>\n")
	writeTestFile(t, dir, "android/gradle/wrapper/gradle-wrapper.properties", "distributionUrl=https\\://old.example/gradle.zip\n")
	writeTestFile(t, dir, "lib/main.dart", "import 'package:flutter/material.dart';\nThemeData(\n  fontFamily: 'OldFont',\n  useMaterial3: true,\n)\n")
	fontSource := writeTestFile(t, dir, "src/NewFont.ttf", "NEW-FONT")

	app := NewApp()
	app.pubspecPath = pubspec
	app.workingDir = dir
	app.projectName = "demo"
	app.currentVersion = ReadVersion(pubspec)

	app.BumpBuildNumber()
	if v := ReadVersion(pubspec); v == nil || v.Build != 2 {
		t.Fatalf("build number not bumped: %+v", v)
	}
	if st := app.GetState(); st.Version != "1.0.0+2" {
		t.Fatalf("state version = %q", st.Version)
	}

	app.ApplyWindowTitle("新标题")
	if title, ok := ReadWindowTitle(dir); !ok || title != "新标题" {
		t.Fatalf("window title = %q, %v", title, ok)
	}
	if !strings.Contains(readTestFile(t, filepath.Join(dir, "windows/runner/CMakeLists.txt")), "/utf-8") {
		t.Fatal("CMakeLists UTF-8 option missing")
	}

	app.ApplyApkLabel("新名称")
	if label, ok := ReadApkLabel(dir); !ok || label != "新名称" {
		t.Fatalf("apk label = %q, %v", label, ok)
	}
	if got := app.GetApkLabel(); !got.OK || got.Value != "新名称" {
		t.Fatalf("GetApkLabel = %+v", got)
	}

	app.ApplyGradleUrl("https\\://new.example/gradle.zip")
	if got := app.GetGradleUrl(); !got.OK || got.Value != "https\\://new.example/gradle.zip" {
		t.Fatalf("GetGradleUrl = %+v", got)
	}

	app.ApplyFontConfig(fontSource, "NewFont", "android")
	if got := app.GetFontConfig(); !got.HasExisting || got.FontFamilyName != "NewFont" || got.Scope != "android" {
		t.Fatalf("GetFontConfig = %+v", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "assets", "NewFont.ttf")); err != nil {
		t.Fatalf("font not copied: %v", err)
	}
	mainContent := readTestFile(t, filepath.Join(dir, "lib/main.dart"))
	if !strings.Contains(mainContent, "fontFamily: Platform.isAndroid ? 'NewFont' : null,") {
		t.Fatalf("main.dart not updated:\n%s", mainContent)
	}
}
