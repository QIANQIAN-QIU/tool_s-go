package main

import "fmt"

type VersionInfo struct {
	Major int `json:"major"`
	Minor int `json:"minor"`
	Patch int `json:"patch"`
	Build int `json:"build"`
}

func (v VersionInfo) VersionString() string {
	return fmt.Sprintf("%d.%d.%d+%d", v.Major, v.Minor, v.Patch, v.Build)
}

func (v VersionInfo) DisplayVersion() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

type ProjectState struct {
	PubspecPath      string `json:"pubspec_path"`
	WorkingDirectory string `json:"working_directory"`
	ProjectName      string `json:"project_name"`
	Version          string `json:"version"`
	Running          bool   `json:"running"`
	HasAndroid       bool   `json:"has_android"`
	HasWindows       bool   `json:"has_windows"`
}

type ConfigValue struct {
	OK    bool   `json:"ok"`
	Value string `json:"value"`
}

type FlutterDevice struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	TargetPlatform string `json:"target_platform"`
}

type RunResult struct {
	NeedSelect bool            `json:"need_select"`
	Devices    []FlutterDevice `json:"devices,omitempty"`
}

type IconConfigInfo struct {
	HasExisting bool   `json:"has_existing"`
	HasAndroid  bool   `json:"has_android"`
	HasWindows  bool   `json:"has_windows"`
	ImagePath   string `json:"image_path"`
}

type FontConfigInfo struct {
	HasExisting    bool   `json:"has_existing"`
	FontFamilyName string `json:"font_family_name"`
	Scope          string `json:"scope"`
}

type ConsoleProcess struct {
	PID  int    `json:"pid"`
	Name string `json:"name"`
	Mem  string `json:"mem"`
	Note string `json:"note"`
}

type SendResult struct {
	OK  bool `json:"ok"`
	Err int  `json:"err"`
}
