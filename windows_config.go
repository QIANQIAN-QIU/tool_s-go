package main

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	windowTitlePattern        = regexp.MustCompile(`window\.Create\(L"([^"]*)"`)
	windowTitleReplacePattern = regexp.MustCompile(`window\.Create\(L"[^"]*"`)

	iconImagePathPattern = regexp.MustCompile(`image_path:\s*"([^"]+)"`)

	launcherIconsSectionPattern = regexp.MustCompile(`(?s)\nflutter_launcher_icons:.*$`)
)

type IconConfig struct {
	HasAndroid bool
	HasWindows bool
	ImagePath  string
}

func windowsMainCppPath(workingDir string) string {
	return filepath.Join(workingDir, "windows", "runner", "main.cpp")
}

func windowsCMakeListsPath(workingDir string) string {
	return filepath.Join(workingDir, "windows", "runner", "CMakeLists.txt")
}

func ReadWindowTitle(workingDir string) (string, bool) {
	data, err := os.ReadFile(windowsMainCppPath(workingDir))
	if err != nil {
		return "", false
	}
	m := windowTitlePattern.FindStringSubmatch(string(data))
	if m == nil {
		return "", false
	}
	return m[1], true
}

func SetWindowTitle(workingDir string, newTitle string) bool {
	path := windowsMainCppPath(workingDir)
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	content := string(data)
	loc := windowTitleReplacePattern.FindStringIndex(content)
	if loc == nil {
		return false
	}
	replacement := `window.Create(L"` + newTitle + `"`
	newContent := content[:loc[0]] + replacement + content[loc[1]:]
	return writeFilePreserveMode(path, []byte(newContent))
}

func EnsureCMakeUtf8Support(workingDir string) bool {
	path := windowsCMakeListsPath(workingDir)
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	content := string(data)
	if strings.Contains(content, "/utf-8") {
		return true
	}
	const insertAfter = `target_compile_definitions(${BINARY_NAME} PRIVATE "NOMINMAX")`
	if !strings.Contains(content, insertAfter) {
		return false
	}
	idx := strings.Index(content, insertAfter)
	newContent := content[:idx] + insertAfter + "\n\ntarget_compile_options(${BINARY_NAME} PRIVATE /utf-8)" + content[idx+len(insertAfter):]
	return writeFilePreserveMode(path, []byte(newContent))
}

func ReadCurrentIconConfig(pubspecPath string) *IconConfig {
	data, err := os.ReadFile(pubspecPath)
	if err != nil {
		return nil
	}
	content := string(data)
	if !strings.Contains(content, "flutter_launcher_icons:") {
		return nil
	}
	cfg := &IconConfig{
		HasAndroid: strings.Contains(content, "android: true"),
		HasWindows: strings.Contains(content, "windows:"),
	}
	if m := iconImagePathPattern.FindStringSubmatch(content); m != nil {
		cfg.ImagePath = m[1]
	}
	return cfg
}

func EnsureLauncherIconsDependency(pubspecPath string) bool {
	data, err := os.ReadFile(pubspecPath)
	if err != nil {
		return false
	}
	content := string(data)
	lines := regexp.MustCompile(`\r?\n`).Split(content, -1)
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "flutter_launcher_icons:") && strings.HasPrefix(line, "  ") {
			return false
		}
	}
	if strings.Contains(content, "dev_dependencies:") {
		content = strings.Replace(content, "dev_dependencies:", "dev_dependencies:\n  flutter_launcher_icons: \"^0.14.3\"", 1)
	} else {
		content = content + "\ndev_dependencies:\n  flutter_launcher_icons: \"^0.14.3\"\n"
	}
	return writeFilePreserveMode(pubspecPath, []byte(content))
}

func ConfigureLauncherIcons(pubspecPath string, iconPath string, hasAndroid bool, hasWindows bool) bool {
	if _, err := os.Stat(pubspecPath); err != nil {
		return false
	}
	workingDir := filepath.Dir(pubspecPath)

	if iconPath != "" {
		assetsDir := filepath.Join(workingDir, "assets")
		if !dirExists(assetsDir) {
			if err := os.MkdirAll(assetsDir, 0o755); err != nil {
				return false
			}
		}
		source, err := os.Open(iconPath)
		if err != nil {
			return false
		}
		defer source.Close()
		destPath := filepath.Join(assetsDir, "icon.png")
		dest, err := os.Create(destPath)
		if err != nil {
			return false
		}
		_, copyErr := io.Copy(dest, source)
		closeErr := dest.Close()
		if copyErr != nil || closeErr != nil {
			return false
		}
	}

	data, err := os.ReadFile(pubspecPath)
	if err != nil {
		return false
	}
	content := string(data)

	var b strings.Builder
	b.WriteString("flutter_launcher_icons:\n")
	if hasAndroid {
		b.WriteString("  android: true\n")
	}
	if hasWindows {
		b.WriteString("  windows:\n")
		b.WriteString("    generate: true\n")
	}
	b.WriteString("  image_path: \"assets/icon.png\"\n")
	iconConfig := b.String()

	newContent := content
	if loc := launcherIconsSectionPattern.FindStringIndex(content); loc != nil {
		newContent = content[:loc[0]]
	}
	result := newContent + "\n" + iconConfig
	return writeFilePreserveMode(pubspecPath, []byte(result))
}
