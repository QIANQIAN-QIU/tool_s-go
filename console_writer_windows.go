package main

import (
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	keyEventType    = 0x0001
	stdInputHandle  = 0xFFFFFFF6
	stdOutputHandle = 0xFFFFFFF5
	invalidHandle   = ^uintptr(0)
)

type keyEventRecord struct {
	KeyDown         int32
	RepeatCount     uint16
	VirtualKeyCode  uint16
	VirtualScanCode uint16
	UnicodeChar     uint16
	ControlKeyState uint32
}

type inputRecord struct {
	EventType uint16
	Padding   uint16
	KeyEvent  keyEventRecord
}

var (
	kernel32            = windows.NewLazySystemDLL("kernel32.dll")
	procFreeConsole     = kernel32.NewProc("FreeConsole")
	procAttachConsole   = kernel32.NewProc("AttachConsole")
	procGetStdHandle    = kernel32.NewProc("GetStdHandle")
	procWriteConsoleW   = kernel32.NewProc("WriteConsoleW")
	procWriteConsoleInW = kernel32.NewProc("WriteConsoleInputW")
)

var shellProcessNames = map[string]bool{
	"powershell.exe":      true,
	"pwsh.exe":            true,
	"cmd.exe":             true,
	"bash.exe":            true,
	"wsl.exe":             true,
	"node.exe":            true,
	"python.exe":          true,
	"pythonw.exe":         true,
	"conhost.exe":         true,
	"windowsterminal.exe": true,
	"wt.exe":              true,
}

func errnoOf(err error) int {
	if err == nil {
		return 0
	}
	if e, ok := err.(syscall.Errno); ok {
		return int(e)
	}
	return 0
}

func freeConsole() {
	_, _, _ = procFreeConsole.Call()
}

func attachConsole(pid int) (bool, int) {
	r, _, callErr := procAttachConsole.Call(uintptr(uint32(pid)))
	if r == 0 {
		return false, errnoOf(callErr)
	}
	return true, 0
}

func getStdHandle(which uintptr) uintptr {
	r, _, _ := procGetStdHandle.Call(which)
	return r
}

func FindProcesses() []ConsoleProcess {
	results := make([]ConsoleProcess, 0)

	cmd := exec.Command("tasklist", "/FO", "CSV", "/NH")
	cmd.SysProcAttr = hiddenSysProcAttr()
	out, err := cmd.Output()
	if err != nil {
		return results
	}

	for _, line := range strings.Split(string(out), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		parts := parseCSVLine(trimmed)
		if len(parts) < 2 {
			continue
		}
		name := strings.TrimSpace(parts[0])
		pid, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil || pid <= 0 {
			continue
		}
		if !shellProcessNames[strings.ToLower(name)] {
			continue
		}
		mem := "?"
		if len(parts) > 4 {
			mem = strings.TrimSpace(parts[4])
		}
		results = append(results, ConsoleProcess{
			PID:  pid,
			Name: name,
			Mem:  mem,
			Note: "",
		})
	}

	return results
}

func parseCSVLine(line string) []string {
	parts := make([]string, 0)
	var current strings.Builder
	inQuotes := false
	for _, ch := range line {
		switch {
		case ch == '"':
			inQuotes = !inQuotes
		case ch == ',' && !inQuotes:
			parts = append(parts, current.String())
			current.Reset()
		default:
			current.WriteRune(ch)
		}
	}
	parts = append(parts, current.String())
	return parts
}

func WriteToConsole(pid int, text string) (bool, int) {
	freeConsole()
	if ok, errCode := attachConsole(pid); !ok {
		return false, errCode
	}

	handle := getStdHandle(stdOutputHandle)
	if handle == invalidHandle || handle == 0 {
		freeConsole()
		return false, 0
	}

	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\n", "\r\n")
	u16 := append(utf16.Encode([]rune(normalized)), 0)

	var written uint32
	var textPtr uintptr
	if len(u16) > 0 {
		textPtr = uintptr(unsafe.Pointer(&u16[0]))
	}
	r, _, callErr := procWriteConsoleW.Call(
		handle,
		textPtr,
		uintptr(len(u16)-1),
		uintptr(unsafe.Pointer(&written)),
		0,
	)
	errCode := 0
	if r == 0 {
		errCode = errnoOf(callErr)
	}

	freeConsole()
	return r != 0, errCode
}

func SendInputToConsole(pid int, text string) (bool, int) {
	freeConsole()
	if ok, errCode := attachConsole(pid); !ok {
		return false, errCode
	}

	handle := getStdHandle(stdInputHandle)
	if handle == invalidHandle || handle == 0 {
		freeConsole()
		return false, 0
	}

	var written uint32
	for _, r := range text {
		for _, down := range []bool{true, false} {
			ir := inputRecord{
				EventType: keyEventType,
				Padding:   0,
				KeyEvent: keyEventRecord{
					KeyDown:         boolToInt32(down),
					RepeatCount:     1,
					VirtualKeyCode:  0,
					VirtualScanCode: 0,
					UnicodeChar:     uint16(r),
					ControlKeyState: 0,
				},
			}
			_, _, _ = procWriteConsoleInW.Call(
				handle,
				uintptr(unsafe.Pointer(&ir)),
				1,
				uintptr(unsafe.Pointer(&written)),
			)
		}
	}

	freeConsole()
	return true, 0
}

func boolToInt32(v bool) int32 {
	if v {
		return 1
	}
	return 0
}
