package main

import (
	"os"

	"golang.org/x/sys/windows"
)

var procAttachConsole = windows.NewLazySystemDLL("kernel32.dll").NewProc("AttachConsole")

// attachConsole connects output to the terminal that launched the app. Release
// builds use the GUI subsystem, so Windows doesn't do this for them. Streams
// that were redirected to a file or pipe are left alone.
func attachConsole() {
	needOut, needErr := !usable(os.Stdout), !usable(os.Stderr)
	if !needOut && !needErr {
		return
	}
	const attachParentProcess = ^uintptr(0)
	if ok, _, _ := procAttachConsole.Call(attachParentProcess); ok == 0 {
		return // started from Explorer: there is no terminal
	}
	con, err := os.OpenFile("CONOUT$", os.O_RDWR, 0)
	if err != nil {
		return
	}
	if needOut {
		os.Stdout = con
	}
	if needErr {
		os.Stderr = con
	}
}

func usable(f *os.File) bool {
	if f == nil {
		return false
	}
	t, err := windows.GetFileType(windows.Handle(f.Fd()))
	return err == nil && t != windows.FILE_TYPE_UNKNOWN
}
