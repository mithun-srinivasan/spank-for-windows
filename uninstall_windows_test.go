package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestUninstallScript(t *testing.T) {
	// Characters that break naive batch quoting.
	root := filepath.Join(t.TempDir(), "A & B (100%) é")
	dirs := map[string]string{}
	for _, d := range []string{"app", "prefs", "desktop", "programs"} {
		dirs[d] = filepath.Join(root, d)
		if err := os.MkdirAll(dirs[d], 0o755); err != nil {
			t.Fatal(err)
		}
	}
	exe := filepath.Join(dirs["app"], "spank.exe")
	keep := filepath.Join(dirs["desktop"], "Other.lnk")
	for _, f := range []string{
		exe, filepath.Join(dirs["app"], "icon.ico"), filepath.Join(dirs["prefs"], "preferences.json"),
		filepath.Join(dirs["desktop"], "Spank.lnk"), filepath.Join(dirs["programs"], "Spank.lnk"), keep,
	} {
		if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Hold the exe open, as a process that is still shutting down would.
	lock, err := os.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(1500*time.Millisecond, func() { lock.Close() })

	cmd, err := uninstallCommand(dirs["app"], dirs["prefs"], dirs["desktop"], dirs["programs"])
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Run(); err != nil {
		t.Logf("script exit: %v", err)
	}

	for _, gone := range []string{
		dirs["app"], dirs["prefs"], filepath.Join(dirs["desktop"], "Spank.lnk"),
		filepath.Join(dirs["programs"], "Spank.lnk"), cmd.Args[2],
	} {
		if _, err := os.Stat(gone); !os.IsNotExist(err) {
			t.Errorf("%s was not removed", gone)
		}
	}
	if _, err := os.Stat(keep); err != nil {
		t.Errorf("unrelated shortcut was removed: %v", err)
	}
}
