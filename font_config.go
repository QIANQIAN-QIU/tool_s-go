package main

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type FontScope string

const (
	FontScopeAndroid FontScope = "android"
	FontScopeWindows FontScope = "windows"
	FontScopeAll     FontScope = "all"
)

func ParseFontScope(value string) FontScope {
	switch value {
	case string(FontScopeAndroid):
		return FontScopeAndroid
	case string(FontScopeWindows):
		return FontScopeWindows
	default:
		return FontScopeAll
	}
}

func (s FontScope) Label() string {
	switch s {
	case FontScopeAndroid:
		return "仅安卓"
	case FontScopeWindows:
		return "仅Windows"
	default:
		return "全设置"
	}
}

type FontConfig struct {
	FontFamilyName string
	Scope          FontScope
}

var (
	fontPlatformPattern = regexp.MustCompile(`fontFamily:\s*Platform\.is(\w+)\s*\?\s*'([^']+)'\s*:\s*null,`)
	fontAllPattern      = regexp.MustCompile(`fontFamily:\s*'([^']+)',`)
	fontFamilyLine      = regexp.MustCompile(`^[ \t]*fontFamily:`)
	fontBlockPattern    = regexp.MustCompile(`\n  fonts:\n(?:    .*\n?)*`)
	fontIndentPattern   = regexp.MustCompile(`^(\s+)`)
)

func ReadCurrentFontConfig(workingDir string) *FontConfig {
	data, err := os.ReadFile(filepath.Join(workingDir, "lib", "main.dart"))
	if err != nil {
		return nil
	}
	lines := regexp.MustCompile(`\r?\n`).Split(string(data), -1)

	var familyName string
	var scope FontScope
	foundFamily := false
	foundScope := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if m := fontPlatformPattern.FindStringSubmatch(trimmed); m != nil {
			familyName = m[2]
			if m[1] == "Android" {
				scope = FontScopeAndroid
			} else {
				scope = FontScopeWindows
			}
			foundFamily = true
			foundScope = true
			continue
		}

		if m := fontAllPattern.FindStringSubmatch(trimmed); m != nil && !strings.Contains(trimmed, "Platform.") {
			familyName = m[1]
			scope = FontScopeAll
			foundFamily = true
			foundScope = true
			continue
		}
	}

	if !foundFamily || !foundScope {
		return nil
	}
	return &FontConfig{FontFamilyName: familyName, Scope: scope}
}

func CopyFontToAssets(workingDir string, fontPath string) bool {
	source, err := os.Open(fontPath)
	if err != nil {
		return false
	}
	defer source.Close()

	assetsDir := filepath.Join(workingDir, "assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		return false
	}

	fileName := filepath.Base(fontPath)
	dest, err := os.Create(filepath.Join(assetsDir, fileName))
	if err != nil {
		return false
	}
	_, copyErr := io.Copy(dest, source)
	closeErr := dest.Close()
	return copyErr == nil && closeErr == nil
}

func ConfigureFontInPubspec(pubspecPath string, fontFileName string, fontFamilyName string) bool {
	data, err := os.ReadFile(pubspecPath)
	if err != nil {
		return false
	}
	content := string(data)

	if loc := fontBlockPattern.FindStringIndex(content); loc != nil {
		content = content[:loc[0]] + content[loc[1]:]
	}

	fontConfig := "\n  fonts:\n    - family: " + fontFamilyName + "\n      fonts:\n        - asset: assets/" + fontFileName + "\n"
	content = strings.Replace(content, "uses-material-design: true", "uses-material-design: true"+fontConfig, 1)
	return writeFilePreserveMode(pubspecPath, []byte(content))
}

func SetFontFamilyInMainDart(workingDir string, fontFamilyName string, scope FontScope) bool {
	path := filepath.Join(workingDir, "lib", "main.dart")
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	content := string(data)

	if scope != FontScopeAll && !strings.Contains(content, "import 'dart:io'") && !strings.Contains(content, `import "dart:io"`) {
		content = "import 'dart:io';\n" + content
	}

	lines := regexp.MustCompile(`\r?\n`).Split(content, -1)
	filtered := make([]string, 0, len(lines)+1)
	for _, line := range lines {
		if fontFamilyLine.MatchString(line) {
			continue
		}
		filtered = append(filtered, line)
	}
	lines = filtered

	var familyLine string
	switch scope {
	case FontScopeAndroid:
		familyLine = "fontFamily: Platform.isAndroid ? '" + fontFamilyName + "' : null,"
	case FontScopeWindows:
		familyLine = "fontFamily: Platform.isWindows ? '" + fontFamilyName + "' : null,"
	default:
		familyLine = "fontFamily: '" + fontFamilyName + "',"
	}

	themeDataIndex := -1
	for i, line := range lines {
		if strings.Contains(line, "ThemeData(") {
			themeDataIndex = i
			break
		}
	}
	if themeDataIndex == -1 {
		return false
	}

	indent := ""
	if themeDataIndex+1 < len(lines) {
		if m := fontIndentPattern.FindStringSubmatch(lines[themeDataIndex+1]); m != nil {
			indent = m[1]
		}
	}

	newLines := make([]string, 0, len(lines)+1)
	newLines = append(newLines, lines[:themeDataIndex+1]...)
	newLines = append(newLines, indent+familyLine)
	newLines = append(newLines, lines[themeDataIndex+1:]...)

	return writeFilePreserveMode(path, []byte(strings.Join(newLines, "\n")))
}
