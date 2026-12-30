package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	apkLabelPattern        = regexp.MustCompile(`android:label="([^"]*)"`)
	apkLabelReplacePattern = regexp.MustCompile(`android:label="[^"]*"`)

	gradleUrlPattern        = regexp.MustCompile(`distributionUrl=([^\r\n]+)`)
	gradleUrlReplacePattern = regexp.MustCompile(`distributionUrl=[^\r\n]*`)
)

func androidManifestPath(workingDir string) string {
	return filepath.Join(workingDir, "android", "app", "src", "main", "AndroidManifest.xml")
}

func gradlePropertiesPath(workingDir string) string {
	return filepath.Join(workingDir, "android", "gradle", "wrapper", "gradle-wrapper.properties")
}

func ReadApkLabel(workingDir string) (string, bool) {
	data, err := os.ReadFile(androidManifestPath(workingDir))
	if err != nil {
		return "", false
	}
	m := apkLabelPattern.FindStringSubmatch(string(data))
	if m == nil {
		return "", false
	}
	return m[1], true
}

func SetApkLabel(workingDir string, newLabel string) bool {
	path := androidManifestPath(workingDir)
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	content := string(data)
	if !strings.Contains(content, "android:label=") {
		return false
	}
	loc := apkLabelReplacePattern.FindStringIndex(content)
	if loc == nil {
		return false
	}
	replacement := `android:label="` + newLabel + `"`
	newContent := content[:loc[0]] + replacement + content[loc[1]:]
	return writeFilePreserveMode(path, []byte(newContent))
}

func ReadGradleDistributionUrl(workingDir string) (string, bool) {
	data, err := os.ReadFile(gradlePropertiesPath(workingDir))
	if err != nil {
		return "", false
	}
	m := gradleUrlPattern.FindStringSubmatch(string(data))
	if m == nil {
		return "", false
	}
	return strings.TrimSpace(m[1]), true
}

func SetGradleDistributionUrl(workingDir string, newUrl string) bool {
	path := gradlePropertiesPath(workingDir)
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	content := string(data)
	if !strings.Contains(content, "distributionUrl=") {
		return false
	}
	loc := gradleUrlReplacePattern.FindStringIndex(content)
	if loc == nil {
		return false
	}
	newContent := content[:loc[0]] + "distributionUrl=" + newUrl + content[loc[1]:]
	return writeFilePreserveMode(path, []byte(newContent))
}

func writeFilePreserveMode(path string, data []byte) bool {
	mode := os.FileMode(0o644)
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	}
	return os.WriteFile(path, data, mode) == nil
}
