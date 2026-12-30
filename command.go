package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
)

type CommandResult struct {
	ExitCode int
	Output   string
}

type CommandService struct {
	onOutput func(string)
	logMu    sync.Mutex
	mu       sync.Mutex
	current  *exec.Cmd
}

func NewCommandService(onOutput func(string)) *CommandService {
	return &CommandService{onOutput: onOutput}
}

func (c *CommandService) log(message string) {
	if c.onOutput == nil {
		return
	}
	c.logMu.Lock()
	defer c.logMu.Unlock()
	c.onOutput(message)
}

func isMirrorWarning(line string) bool {
	return strings.Contains(line, "Flutter assets will be downloaded from") ||
		strings.Contains(line, "Make sure you trust this source")
}

func hiddenSysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
}

func (c *CommandService) Run(executable string, args []string, workingDir string) CommandResult {
	c.log(fmt.Sprintf("> %s %s", executable, strings.Join(args, " ")))

	cmdArgs := append([]string{"/C", executable}, args...)
	cmd := exec.Command("cmd", cmdArgs...)
	cmd.Dir = workingDir
	cmd.SysProcAttr = hiddenSysProcAttr()

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		c.log("[EXCEPTION] " + err.Error())
		return CommandResult{ExitCode: -1, Output: err.Error()}
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		c.log("[EXCEPTION] " + err.Error())
		return CommandResult{ExitCode: -1, Output: err.Error()}
	}

	if err := cmd.Start(); err != nil {
		c.log("[EXCEPTION] " + err.Error())
		return CommandResult{ExitCode: -1, Output: err.Error()}
	}

	c.mu.Lock()
	c.current = cmd
	c.mu.Unlock()

	var stdoutBuf, stderrBuf strings.Builder
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		scanner := bufio.NewScanner(stdoutPipe)
		scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
		for scanner.Scan() {
			line := strings.TrimSuffix(scanner.Text(), "\r")
			if isMirrorWarning(line) {
				continue
			}
			stdoutBuf.WriteString(line)
			stdoutBuf.WriteString("\n")
			c.log(line)
		}
	}()

	go func() {
		defer wg.Done()
		scanner := bufio.NewScanner(stderrPipe)
		scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
		for scanner.Scan() {
			line := strings.TrimSuffix(scanner.Text(), "\r")
			if isMirrorWarning(line) {
				continue
			}
			stderrBuf.WriteString(line)
			stderrBuf.WriteString("\n")
			c.log("[ERR] " + line)
		}
	}()

	exitCode := 0
	waitErr := cmd.Wait()
	if waitErr != nil {
		if ee, ok := waitErr.(*exec.ExitError); ok {
			exitCode = ee.ExitCode()
		} else {
			exitCode = -1
		}
	}
	wg.Wait()

	c.mu.Lock()
	if c.current == cmd {
		c.current = nil
	}
	c.mu.Unlock()

	output := strings.TrimSpace(stdoutBuf.String() + "\n" + stderrBuf.String())
	return CommandResult{ExitCode: exitCode, Output: output}
}

func runHidden(executable string, args ...string) {
	cmd := exec.Command(executable, args...)
	cmd.SysProcAttr = hiddenSysProcAttr()
	_ = cmd.Run()
}

func (c *CommandService) KillCurrentProcess() {
	c.mu.Lock()
	cmd := c.current
	c.current = nil
	c.mu.Unlock()

	if cmd != nil && cmd.Process != nil {
		pid := cmd.Process.Pid
		runHidden("taskkill", "/T", "/F", "/PID", strconv.Itoa(pid))
		_ = cmd.Process.Kill()
		c.log(fmt.Sprintf("进程已终止 (PID: %d)", pid))
	}

	runHidden("taskkill", "/F", "/IM", "java.exe")
	runHidden("taskkill", "/F", "/IM", "gradle.exe")
}

func extractJSONArray(output string) string {
	lines := strings.Split(output, "\n")
	jsonLines := make([]string, 0)
	inArray := false
	depth := 0

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !inArray && strings.HasPrefix(trimmed, "[") {
			inArray = true
		}
		if inArray {
			jsonLines = append(jsonLines, line)
			depth += strings.Count(trimmed, "[") - strings.Count(trimmed, "]")
			if depth <= 0 {
				break
			}
		}
	}

	return strings.Join(jsonLines, "\n")
}

func ParseFlutterDevices(output string) ([]FlutterDevice, error) {
	jsonStr := extractJSONArray(output)
	if jsonStr == "" {
		return []FlutterDevice{}, nil
	}
	var raw []map[string]any
	if err := json.Unmarshal([]byte(jsonStr), &raw); err != nil {
		return nil, err
	}
	devices := make([]FlutterDevice, 0, len(raw))
	for _, item := range raw {
		id, _ := item["id"].(string)
		name := "Unknown"
		if v, ok := item["name"]; ok && v != nil {
			if s, ok := v.(string); ok {
				name = s
			}
		}
		targetPlatform, _ := item["targetPlatform"].(string)
		if !strings.Contains(strings.ToLower(targetPlatform), "android") {
			continue
		}
		devices = append(devices, FlutterDevice{
			ID:             id,
			Name:           name,
			TargetPlatform: targetPlatform,
		})
	}
	return devices, nil
}

func (c *CommandService) GetFlutterDevices(workingDir string) []FlutterDevice {
	result := c.Run("flutter", []string{"devices", "--machine"}, workingDir)
	if result.ExitCode != 0 {
		return []FlutterDevice{}
	}
	devices, err := ParseFlutterDevices(result.Output)
	if err != nil {
		c.log("[解析设备列表失败] " + err.Error())
		return []FlutterDevice{}
	}
	return devices
}
