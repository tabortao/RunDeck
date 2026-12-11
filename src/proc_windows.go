//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// jobObject is a Windows job that owns the app's whole process tree, so
// stopping kills every child the app spawned, not just its root.
type jobObject struct {
	h windows.Handle
}

func newJobObject() (*jobObject, error) {
	h, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, err
	}
	var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(
		h,
		windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
	); err != nil {
		windows.CloseHandle(h)
		return nil, err
	}
	return &jobObject{h: h}, nil
}

func (j *jobObject) assign(pid int) error {
	if j == nil || j.h == 0 {
		return errors.New("job 未创建")
	}
	h, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	return windows.AssignProcessToJobObject(j.h, h)
}

func (j *jobObject) terminate() {
	if j == nil || j.h == 0 {
		return
	}
	_ = windows.TerminateJobObject(j.h, 1)
}

func (j *jobObject) close() {
	if j == nil || j.h == 0 {
		return
	}
	windows.CloseHandle(j.h)
	j.h = 0
}

// resolveLaunch turns the config into the real executable and arguments,
// wrapping .bat/.cmd and .ps1 files so they run without a console window.
func resolveLaunch(cfg AppConfig) (string, []string, error) {
	exe := strings.TrimSpace(cfg.Exe)
	if exe == "" {
		return "", nil, errors.New("未设置可执行文件")
	}
	exe = strings.Trim(exe, `"`)
	exe = os.ExpandEnv(exe)
	if st, err := os.Stat(exe); err != nil || st.IsDir() {
		return "", nil, fmt.Errorf("找不到可执行文件: %s", exe)
	}
	args := splitArgs(cfg.Args)
	switch strings.ToLower(filepath.Ext(exe)) {
	case ".bat", ".cmd":
		line := syscall.EscapeArg(exe)
		if rest := strings.TrimSpace(cfg.Args); rest != "" {
			line += " " + rest
		}
		comspec := os.Getenv("ComSpec")
		if comspec == "" {
			comspec = filepath.Join(os.Getenv("SystemRoot"), `System32\cmd.exe`)
		}
		// /s keeps cmd.exe's quote stripping predictable for the whole line.
		return comspec, []string{"/d", "/s", "/c", line}, nil
	case ".ps1":
		ps := "powershell.exe"
		launch := []string{"-NoLogo", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", exe}
		return ps, append(launch, args...), nil
	}
	return exe, args, nil
}

// startProcess launches the app hidden, with its output going to logs.
func startProcess(cfg AppConfig, logs *LogBuffer) (*exec.Cmd, *jobObject, error) {
	exe, args, err := resolveLaunch(cfg)
	if err != nil {
		return nil, nil, err
	}
	cmd := exec.Command(exe, args...)
	cmd.Args[0] = exe
	if cfg.Dir != "" {
		cmd.Dir = os.ExpandEnv(cfg.Dir)
	}
	env := parseEnv(cfg.Env)
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	cmd.Stdout = logs
	cmd.Stderr = logs
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: windows.CREATE_NO_WINDOW | windows.CREATE_NEW_PROCESS_GROUP,
	}

	job, jobErr := newJobObject()
	if err := cmd.Start(); err != nil {
		if jobErr == nil {
			job.close()
		}
		return nil, nil, err
	}
	if jobErr == nil {
		if err := job.assign(cmd.Process.Pid); err != nil {
			// Without a job we still stop the process, then its tree by PID.
			job.close()
			job = nil
		}
	}
	return cmd, job, nil
}

// killTree force-stops a process and everything it spawned, for a process
// that could not be put in a job.
func killTree(pid int) {
	if pid <= 0 {
		return
	}
	cmd := exec.Command("taskkill.exe", "/PID", fmt.Sprint(pid), "/T", "/F")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	_ = cmd.Run()
}

// Small process helpers, used to check that a stopped app is really gone.
const stillActive = 259

func openProcess(pid int) (windows.Handle, error) {
	return windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
}

func closeHandle(h windows.Handle) { windows.CloseHandle(h) }

func exitCodeOf(h windows.Handle) (int, error) {
	var code uint32
	if err := windows.GetExitCodeProcess(h, &code); err != nil {
		return 0, err
	}
	return int(code), nil
}
