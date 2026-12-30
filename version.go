package main

import (
	"os"
	"regexp"
	"strconv"

	"gopkg.in/yaml.v3"
)

var versionPattern = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)\+(\d+)$`)

var versionLinePattern = regexp.MustCompile(`(?m)^([ \t]*version:[ \t]*)\d+\.\d+\.\d+\+\d+`)

type pubspecDoc struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
}

func parsePubspec(pubspecPath string) (*pubspecDoc, error) {
	data, err := os.ReadFile(pubspecPath)
	if err != nil {
		return nil, err
	}
	var doc pubspecDoc
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	return &doc, nil
}

func ReadVersion(pubspecPath string) *VersionInfo {
	doc, err := parsePubspec(pubspecPath)
	if err != nil || doc.Version == "" {
		return nil
	}
	m := versionPattern.FindStringSubmatch(doc.Version)
	if m == nil {
		return nil
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	patch, _ := strconv.Atoi(m[3])
	build, _ := strconv.Atoi(m[4])
	return &VersionInfo{Major: major, Minor: minor, Patch: patch, Build: build}
}

func BumpVersion(current VersionInfo) VersionInfo {
	major := current.Major
	minor := current.Minor
	patch := current.Patch + 1

	if patch >= 10 {
		patch = 0
		minor++
		if minor >= 10 {
			minor = 0
			major++
		}
	}

	return VersionInfo{
		Major: major,
		Minor: minor,
		Patch: patch,
		Build: current.Build,
	}
}

func BumpBuild(current VersionInfo) VersionInfo {
	return VersionInfo{
		Major: current.Major,
		Minor: current.Minor,
		Patch: current.Patch,
		Build: current.Build + 1,
	}
}

func WriteVersion(pubspecPath string, newVersion VersionInfo) bool {
	data, err := os.ReadFile(pubspecPath)
	if err != nil {
		return false
	}
	content := string(data)
	loc := versionLinePattern.FindStringSubmatchIndex(content)
	if loc == nil {
		return false
	}
	prefix := content[loc[2]:loc[3]]
	newContent := content[:loc[0]] + prefix + newVersion.VersionString() + content[loc[1]:]
	return writeFilePreserveMode(pubspecPath, []byte(newContent))
}

func GetProjectName(pubspecPath string) string {
	doc, err := parsePubspec(pubspecPath)
	if err != nil {
		return ""
	}
	return doc.Name
}
