package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

// uninstallScript deletes everything build.bat installed, then itself. Paths
// arrive as environment variables so none need escaping. It waits with ping
// because timeout refuses to run without a console.
const uninstallScript = `@echo off
for /l %%i in (1,1,30) do (
  del /f /q "%SPANK_DIR%\spank.exe" >nul 2>&1
  if exist "%SPANK_DIR%\spank.exe" ping -n 2 127.0.0.1 >nul
)
rmdir /s /q "%SPANK_DIR%" >nul 2>&1
rmdir /s /q "%SPANK_PREFS%" >nul 2>&1
del /f /q "%SPANK_DESKTOP%\Spank.lnk" >nul 2>&1
del /f /q "%SPANK_PROGRAMS%\Spank.lnk" >nul 2>&1
(goto) 2>nul & del /f /q "%~f0"
`

// installDir is where build.bat puts the app.
func installDir() (string, error) {
	local, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	return filepath.Join(local, "Spank"), err
}

// installed reports whether this process is the installed copy, as opposed to
// a downloaded exe or a development build.
func installed() bool {
	dir, err := installDir()
	if err != nil {
		return false
	}
	exe, err := os.Executable()
	return err == nil && strings.EqualFold(filepath.Dir(exe), dir)
}

// startUninstall launches the cleanup script, which waits for the app to exit.
func startUninstall(prefsDir string) error {
	dir, err := installDir()
	if err != nil {
		return fmt.Errorf("find install folder: %w", err)
	}
	desktop, err := windows.KnownFolderPath(windows.FOLDERID_Desktop, 0)
	if err != nil {
		return fmt.Errorf("find desktop: %w", err)
	}
	programs, err := windows.KnownFolderPath(windows.FOLDERID_Programs, 0)
	if err != nil {
		return fmt.Errorf("find Start menu: %w", err)
	}
	cmd, err := uninstallCommand(dir, prefsDir, desktop, programs)
	if err != nil {
		return err
	}
	return cmd.Start()
}

func uninstallCommand(dir, prefs, desktop, programs string) (*exec.Cmd, error) {
	f, err := os.CreateTemp("", "spank-uninstall-*.bat")
	if err != nil {
		return nil, fmt.Errorf("create uninstall script: %w", err)
	}
	_, err = f.WriteString(strings.ReplaceAll(uninstallScript, "\n", "\r\n"))
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return nil, fmt.Errorf("write uninstall script: %w", err)
	}

	cmd := exec.Command("cmd.exe", "/c", f.Name())
	cmd.Dir = os.TempDir() // a process can't delete its own working directory
	cmd.Env = append(os.Environ(),
		"SPANK_DIR="+dir, "SPANK_PREFS="+prefs, "SPANK_DESKTOP="+desktop, "SPANK_PROGRAMS="+programs)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	return cmd, nil
}
